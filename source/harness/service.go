package harness

import "bytes"
import "crypto/sha256"
import "encoding/hex"
import "encoding/json"
import "errors"
import "fmt"
import "sync"

// Backend supplies tools and world-specific validation. It owns concurrency
// around staging and commit. All operations in one prepared batch must become
// visible together; Abort releases staged resources without changing state.
type Backend interface {
	CurrentRevision() Revision
	Tools(principal Principal) []Tool
	Read(principal Principal, tool string, args json.RawMessage) (any, *Rejection, error)
	Prepare(principal Principal, policy Policy, revision Revision, operations []Operation) (CommitFunc, AbortFunc, *Rejection, error)
}

// Service is the policy and transaction boundary used by every caller. It
// serializes invocations, enforces revisions and idempotency, executes reads,
// and records an audit trail. It never interprets operation payloads.
type Service struct {
	mu          sync.Mutex
	backend     Backend
	grants      map[PrincipalID]grant
	audit       []AuditRecord
	idempotency map[string]idempotentResult
	nextAudit   uint64
}

type grant struct {
	principal Principal
	policy    Policy
}

type idempotentResult struct {
	fingerprint string
	result      Result
}

// NewService creates a service with no principals. Use Grant before calling.
func NewService(backend Backend) (*Service, error) {
	if backend == nil {
		return nil, errors.New("harness.NewService: nil backend")
	}
	return &Service{
		backend:     backend,
		grants:      make(map[PrincipalID]grant),
		idempotency: make(map[string]idempotentResult),
	}, nil
}

// Grant registers or replaces a principal and its policy.
func (s *Service) Grant(principal Principal, policy Policy) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.grants[principal.ID] = grant{principal: principal, policy: clonePolicy(policy)}
}

// Revoke removes a principal. Already running calls finish; later calls fail.
func (s *Service) Revoke(id PrincipalID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.grants, id)
}

// Revision returns the current committed world revision.
func (s *Service) Revision() Revision {
	return s.backend.CurrentRevision()
}

// Tools returns the tools visible to a principal after policy filtering.
func (s *Service) Tools(principal Principal) []Tool {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.grants[principal.ID]
	if ok == false || g.principal.Active == false || principal.Active == false {
		return nil
	}
	allowed := make(map[string]bool, len(g.policy.AllowReadTools)+len(g.policy.AllowWriteKinds))
	for _, name := range g.policy.AllowReadTools {
		allowed[name] = true
	}
	for _, kind := range g.policy.AllowWriteKinds {
		allowed["write:"+kind] = true
	}
	tools := s.backend.Tools(g.principal)
	out := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		if tool.Write == false {
			if allowed[tool.Name] == true {
				out = append(out, tool)
			}
			continue
		}
		if g.policy.ReadOnly == false && len(g.policy.AllowWriteKinds) > 0 {
			out = append(out, tool)
		}
	}
	return out
}

// Audit returns a copy of the audit trail in invocation order.
func (s *Service) Audit() []AuditRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]AuditRecord(nil), s.audit...)
}

// Invoke performs one tool call. It is safe to call concurrently.
func (s *Service) Invoke(principal Principal, call Call) Result {
	s.mu.Lock()
	defer s.mu.Unlock()

	before := s.backend.CurrentRevision()
	result := Result{Revision: before, Tool: call.Tool}

	g, granted := s.grants[principal.ID]
	if granted == false || principal.Active == false || g.principal.Active == false {
		result.Rejection = reject("unauthorized", "principal is unknown or inactive")
		s.record(principal.ID, call.Tool, false, false, result, before)
		return result
	}
	if len(call.Args) == 0 {
		call.Args = json.RawMessage("{}")
	}
	if json.Valid(call.Args) == false {
		result.Rejection = reject("invalid_arguments", "arguments are not valid JSON")
		s.record(principal.ID, call.Tool, false, false, result, before)
		return result
	}

	tools := s.backend.Tools(g.principal)
	var selected *Tool
	for i := range tools {
		if tools[i].Name == call.Tool {
			selected = &tools[i]
			break
		}
	}
	if selected == nil {
		result.Rejection = reject("unknown_tool", fmt.Sprintf("tool %q is not available", call.Tool))
		s.record(principal.ID, call.Tool, false, false, result, before)
		return result
	}
	result.ReadOnly = selected.Write == false

	if selected.Write == false {
		if allowedRead(g.policy, call.Tool) == false {
			result.Rejection = reject("forbidden", fmt.Sprintf("principal may not use read tool %q", call.Tool))
			s.record(principal.ID, call.Tool, false, false, result, before)
			return result
		}
		data, rejection, err := s.backend.Read(g.principal, call.Tool, call.Args)
		result.Data = data
		if rejection != nil {
			result.Rejection = rejection
		} else if err != nil {
			result.Rejection = reject("backend_error", err.Error())
		} else {
			result.OK = true
		}
		result.Revision = s.backend.CurrentRevision()
		s.record(principal.ID, call.Tool, false, false, result, before)
		return result
	}

	fingerprint := callFingerprint(g.principal.ID, call)
	if call.IdempotencyKey != "" {
		if cached, ok := s.idempotency[idempotencyKey(g.principal.ID, call.IdempotencyKey)]; ok == true {
			if cached.fingerprint != fingerprint {
				result.Rejection = reject("idempotency_conflict", "idempotency key was already used for different arguments")
				s.record(principal.ID, call.Tool, true, false, result, before)
				return result
			}
			replay := cached.result
			replay.Idempotent = true
			s.record(principal.ID, call.Tool, true, true, replay, before)
			return replay
		}
	}

	envelope, rejection := decodeWriteEnvelope(call.Args)
	if rejection != nil {
		result.Rejection = rejection
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	expected, rejection := resolveRevision(call.ExpectedRevision, envelope.ExpectedRevision)
	if rejection != nil {
		result.Rejection = rejection
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	if expected == nil {
		result.Rejection = reject("revision_required", "write calls must include expected_revision from an observation")
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	if *expected != before {
		result.Rejection = reject("stale_revision", fmt.Sprintf("expected revision %d but world is at %d", *expected, before))
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	if rejection = validateBatch(g.policy, envelope.Operations); rejection != nil {
		result.Rejection = rejection
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}

	commit, abort, rejection, err := s.backend.Prepare(g.principal, g.policy, before, envelope.Operations)
	if rejection != nil {
		result.Rejection = rejection
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	if err != nil {
		result.Rejection = reject("backend_error", err.Error())
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	if commit == nil {
		result.Rejection = reject("backend_error", "backend prepared no commit operation")
		if abort != nil {
			abort()
		}
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}

	committed, err := commit()
	if err != nil {
		if abort != nil {
			abort()
		}
		result.Rejection = reject("commit_failed", err.Error())
		result.Revision = s.backend.CurrentRevision()
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	if committed.Revision <= before {
		result.Rejection = reject("commit_failed", "commit did not advance the world revision")
		result.Revision = s.backend.CurrentRevision()
		s.record(principal.ID, call.Tool, true, false, result, before)
		return result
	}
	receipt := &Receipt{Revision: committed.Revision, Applied: committed.Applied}
	result.OK = true
	result.Revision = committed.Revision
	result.Receipt = receipt
	s.record(principal.ID, call.Tool, true, false, result, before)

	if call.IdempotencyKey != "" && result.OK == true {
		copy_result := result
		copy_result.Data = nil
		s.idempotency[idempotencyKey(g.principal.ID, call.IdempotencyKey)] = idempotentResult{fingerprint: fingerprint, result: copy_result}
	}
	return result
}

func (s *Service) record(principal PrincipalID, tool string, write, idempotent bool, result Result, before Revision) {
	s.nextAudit++
	record := AuditRecord{
		Sequence: s.nextAudit, Principal: principal, Tool: tool, Write: write,
		OK: result.OK, Idempotent: idempotent, RevisionBefore: before, RevisionAfter: s.backend.CurrentRevision(),
	}
	if result.Rejection != nil {
		record.Code = result.Rejection.Code
	}
	s.audit = append(s.audit, record)
}

func allowedRead(policy Policy, tool string) bool {
	for _, name := range policy.AllowReadTools {
		if name == tool {
			return true
		}
	}
	return false
}

func clonePolicy(policy Policy) Policy {
	policy.AllowReadTools = append([]string(nil), policy.AllowReadTools...)
	policy.AllowWriteKinds = append([]string(nil), policy.AllowWriteKinds...)
	return policy
}

type writeEnvelope struct {
	Operations       []Operation `json:"operations"`
	ExpectedRevision *Revision   `json:"expected_revision,omitempty"`
}

func decodeWriteEnvelope(args json.RawMessage) (writeEnvelope, *Rejection) {
	var envelope writeEnvelope
	decoder := json.NewDecoder(bytes.NewReader(args))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&envelope); err != nil {
		return envelope, reject("invalid_arguments", err.Error())
	}
	if decoder.More() {
		return envelope, reject("invalid_arguments", "arguments contain trailing data")
	}
	return envelope, nil
}

func resolveRevision(callRevision, argumentRevision *Revision) (*Revision, *Rejection) {
	if callRevision != nil && argumentRevision != nil && *callRevision != *argumentRevision {
		return nil, reject("revision_conflict", "call and argument expected_revision values differ")
	}
	if callRevision != nil {
		return callRevision, nil
	}
	return argumentRevision, nil
}

func validateBatch(policy Policy, operations []Operation) *Rejection {
	if policy.ReadOnly == true {
		return reject("forbidden", "principal has a read-only policy")
	}
	if len(operations) == 0 {
		return reject("empty_batch", "a write must contain at least one operation")
	}
	max := policy.MaxOperations
	if max <= 0 {
		max = 32
	}
	if len(operations) > max {
		return reject("batch_too_large", fmt.Sprintf("batch has %d operations; limit is %d", len(operations), max))
	}
	allowed := make(map[string]bool, len(policy.AllowWriteKinds))
	for _, kind := range policy.AllowWriteKinds {
		allowed[kind] = true
	}
	seen := make(map[string]bool, len(operations))
	for i, operation := range operations {
		if operation.ID == "" {
			return reject("invalid_operation", fmt.Sprintf("operation %d has no id", i))
		}
		if seen[operation.ID] == true {
			return reject("duplicate_operation_id", fmt.Sprintf("operation id %q is repeated", operation.ID))
		}
		seen[operation.ID] = true
		if operation.Kind == "" {
			return reject("invalid_operation", fmt.Sprintf("operation %q has no kind", operation.ID))
		}
		if allowed[operation.Kind] == false {
			return reject("forbidden_operation", fmt.Sprintf("operation kind %q is not allowed", operation.Kind))
		}
		if len(operation.Payload) > 0 && json.Valid(operation.Payload) == false {
			return reject("invalid_operation", fmt.Sprintf("operation %q payload is not valid JSON", operation.ID))
		}
	}
	return nil
}

func reject(code, message string) *Rejection {
	return &Rejection{Code: code, Message: message}
}

func idempotencyKey(principal PrincipalID, key string) string {
	return string(principal) + "\x00" + key
}

func callFingerprint(principal PrincipalID, call Call) string {
	hash := sha256.New()
	hash.Write([]byte(principal))
	hash.Write([]byte{0})
	hash.Write([]byte(call.Tool))
	hash.Write([]byte{0})
	hash.Write(call.Args)
	return hex.EncodeToString(hash.Sum(nil))
}
