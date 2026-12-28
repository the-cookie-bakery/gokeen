package harness

import "encoding/json"
import "fmt"
import "testing"

type fakeBackend struct {
	revision     Revision
	commits      int
	committed    []Operation
	aborted      int
	failCommit   bool
	rejectKind   string
	readValue    any
	lastPrepared []Operation
}

func (f *fakeBackend) CurrentRevision() Revision { return f.revision }

func (f *fakeBackend) Tools(Principal) []Tool {

	schema := json.RawMessage(`{"type":"object"}`)
	return []Tool{
		{Name: "where", Description: "locate", InputSchema: schema},
		{Name: "place", Description: "place things", Write: true, InputSchema: schema},
	}

}

func (f *fakeBackend) Read(Principal, string, json.RawMessage) (any, *Rejection, error) {
	return f.readValue, nil, nil
}

func (f *fakeBackend) Prepare(_ Principal, _ Policy, revision Revision, operations []Operation) (CommitFunc, AbortFunc, *Rejection, error) {

	if f.rejectKind != "" {
		for _, operation := range operations {
			if operation.Kind == f.rejectKind {
				return nil, nil, reject("overlaps_actor", "an actor occupies the cell"), nil
			}
		}
	}
	f.lastPrepared = append([]Operation(nil), operations...)
	abort := func() { f.aborted++ }
	commit := func() (CommitResult, error) {

		if f.failCommit == true {
			return CommitResult{}, fmt.Errorf("harness.Service.Commit: Apply failed")
		}
		if revision != f.revision {
			return CommitResult{}, fmt.Errorf("harness.Service.Commit: Stale at commit")
		}
		f.revision++
		f.commits++
		f.committed = append(f.committed, operations...)
		applied := make([]Applied, 0, len(operations))
		for _, operation := range operations {
			applied = append(applied, Applied{OperationID: operation.ID, Object: "obj_" + operation.ID, Kind: operation.Kind})
		}
		return CommitResult{Revision: f.revision, Applied: applied}, nil

	}
	return commit, abort, nil, nil

}

func testService(t *testing.T, backend Backend, policy Policy) *Service {

	t.Helper()
	service, err := NewService(backend)
	if err != nil {
		t.Fatal(err)
	}
	service.Grant(Principal{ID: "elder", Active: true}, policy)
	return service

}

func writeCall(t *testing.T, revision Revision, key string, operations ...Operation) Call {

	t.Helper()
	args, err := json.Marshal(writeEnvelope{Operations: operations, ExpectedRevision: &revision})
	if err != nil {
		t.Fatal(err)
	}
	return Call{Tool: "place", Args: args, IdempotencyKey: key}

}

func TestService_ReadDoesNotMutate(t *testing.T) {

	backend := &fakeBackend{revision: 3, readValue: "here"}
	service := testService(t, backend, Policy{AllowReadTools: []string{"where"}})
	result := service.Invoke(Principal{ID: "elder", Active: true}, Call{Tool: "where", Args: json.RawMessage(`{}`)})
	if result.OK == false || result.Revision != 3 || result.Data != "here" || backend.commits != 0 {
		t.Fatalf("read result = %+v backend commits = %d", result, backend.commits)
	}

}

func TestService_AtomicBatchAndRevision(t *testing.T) {

	backend := &fakeBackend{revision: 1}
	policy := Policy{AllowWriteKinds: []string{"tile", "item"}, MaxOperations: 4}
	service := testService(t, backend, policy)
	result := service.Invoke(Principal{ID: "elder", Active: true}, writeCall(t, 1, "", Operation{ID: "a", Kind: "tile"}, Operation{ID: "b", Kind: "item"}))
	if result.OK == false || result.Receipt == nil || len(result.Receipt.Applied) != 2 || backend.revision != 2 {
		t.Fatalf("write result = %+v revision = %d", result, backend.revision)
	}
	stale := service.Invoke(Principal{ID: "elder", Active: true}, writeCall(t, 1, "", Operation{ID: "c", Kind: "tile"}))
	if stale.OK == true || stale.Rejection == nil || stale.Rejection.Code != "stale_revision" || backend.revision != 2 {
		t.Fatalf("stale = %+v", stale)
	}

}

func TestService_RejectedBatchLeavesNoChanges(t *testing.T) {

	backend := &fakeBackend{revision: 1, rejectKind: "item"}
	policy := Policy{AllowWriteKinds: []string{"tile", "item"}}
	service := testService(t, backend, policy)
	result := service.Invoke(Principal{ID: "elder", Active: true}, writeCall(t, 1, "", Operation{ID: "a", Kind: "tile"}, Operation{ID: "b", Kind: "item"}))
	if result.OK == true || result.Rejection == nil || result.Rejection.Code != "overlaps_actor" {
		t.Fatalf("result = %+v", result)
	}
	if backend.revision != 1 || backend.commits != 0 {
		t.Fatalf("rejected batch mutated backend")
	}

}

func TestService_ForbiddenAndReadOnly(t *testing.T) {

	backend := &fakeBackend{revision: 1}
	service := testService(t, backend, Policy{AllowReadTools: []string{"where"}, AllowWriteKinds: []string{"tile"}})
	forbidden := service.Invoke(Principal{ID: "elder", Active: true}, writeCall(t, 1, "", Operation{ID: "a", Kind: "item"}))
	if forbidden.OK == true || forbidden.Rejection.Code != "forbidden_operation" {
		t.Fatalf("forbidden = %+v", forbidden)
	}
	noRead := service.Invoke(Principal{ID: "elder", Active: true}, Call{Tool: "where"})
	if noRead.OK == false {
		t.Fatalf("allowed read failed: %+v", noRead)
	}
	service.Grant(Principal{ID: "reader", Active: true}, Policy{ReadOnly: true, AllowReadTools: []string{"where"}})
	readOnly := service.Invoke(Principal{ID: "reader", Active: true}, writeCall(t, 1, "", Operation{ID: "a", Kind: "tile"}))
	if readOnly.OK == true || readOnly.Rejection.Code != "forbidden" {
		t.Fatalf("read only = %+v", readOnly)
	}
	unknown := service.Invoke(Principal{ID: "elder", Active: true}, Call{Tool: "teleport"})
	if unknown.OK == true || unknown.Rejection.Code != "unknown_tool" {
		t.Fatalf("unknown = %+v", unknown)
	}

}

func TestService_IdempotencyAndAudit(t *testing.T) {

	backend := &fakeBackend{revision: 1}
	service := testService(t, backend, Policy{AllowWriteKinds: []string{"tile"}})
	call := writeCall(t, 1, "bridge-1", Operation{ID: "a", Kind: "tile"})
	first := service.Invoke(Principal{ID: "elder", Active: true}, call)
	second := service.Invoke(Principal{ID: "elder", Active: true}, call)
	if first.OK == false || second.OK == false || second.Idempotent == false || backend.commits != 1 {
		t.Fatalf("first = %+v second = %+v commits = %d", first, second, backend.commits)
	}
	conflict := writeCall(t, 1, "bridge-1", Operation{ID: "other", Kind: "tile"})
	conflicting := service.Invoke(Principal{ID: "elder", Active: true}, conflict)
	if conflicting.OK == true || conflicting.Rejection.Code != "idempotency_conflict" {
		t.Fatalf("conflict = %+v", conflicting)
	}
	audit := service.Audit()
	if len(audit) != 3 || audit[1].Idempotent == false || audit[2].Code != "idempotency_conflict" {
		t.Fatalf("audit = %+v", audit)
	}

}

func TestService_CommitFailureRollsBack(t *testing.T) {

	backend := &fakeBackend{revision: 1, failCommit: true}
	service := testService(t, backend, Policy{AllowWriteKinds: []string{"tile"}})
	result := service.Invoke(Principal{ID: "elder", Active: true}, writeCall(t, 1, "", Operation{ID: "a", Kind: "tile"}))
	if result.OK == true || result.Rejection.Code != "commit_failed" || backend.aborted != 1 || backend.revision != 1 {
		t.Fatalf("result = %+v aborted = %d revision = %d", result, backend.aborted, backend.revision)
	}

}

func TestService_RequiresRevisionAndUniqueOperationIDs(t *testing.T) {

	backend := &fakeBackend{revision: 1}
	service := testService(t, backend, Policy{AllowWriteKinds: []string{"tile"}})
	missing := service.Invoke(Principal{ID: "elder", Active: true}, Call{Tool: "place", Args: json.RawMessage(`{"operations":[{"id":"a","kind":"tile"}]}`)})
	if missing.OK == true || missing.Rejection.Code != "revision_required" {
		t.Fatalf("missing revision = %+v", missing)
	}
	duplicate := service.Invoke(Principal{ID: "elder", Active: true}, writeCall(t, 1, "", Operation{ID: "a", Kind: "tile"}, Operation{ID: "a", Kind: "tile"}))
	if duplicate.OK == true || duplicate.Rejection.Code != "duplicate_operation_id" {
		t.Fatalf("duplicate = %+v", duplicate)
	}

}
