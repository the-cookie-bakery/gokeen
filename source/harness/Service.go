package harness

import "encoding/json"
import "errors"
import "fmt"
import "sync"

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

// NewService creates a service with no principals. Use Grant before calling.
func NewService(backend Backend) (*Service, error) {

	if backend != nil {
		return &Service{
			backend:     backend,
			grants:      make(map[PrincipalID]grant),
			idempotency: make(map[string]idempotentResult),
		}, nil
	} else {
		return nil, errors.New("harness.NewService: nil backend")
	}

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
	if (ok == true && g.principal.Active == true) && principal.Active == true {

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

	} else {
		return nil
	}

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

func (s *Service) record(principal PrincipalID, tool string, is_write, is_idempotent bool, result Result, before Revision) {

	s.nextAudit++
	record := AuditRecord{
		Sequence: s.nextAudit, Principal: principal, Tool: tool, Write: is_write,
		OK: result.OK, Idempotent: is_idempotent, RevisionBefore: before, RevisionAfter: s.backend.CurrentRevision(),
	}
	if result.Rejection != nil {
		record.Code = result.Rejection.Code
	}
	s.audit = append(s.audit, record)

}
