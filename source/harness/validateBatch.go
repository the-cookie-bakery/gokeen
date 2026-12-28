package harness

import "encoding/json"
import "fmt"

func validateBatch(policy Policy, operations []Operation) *Rejection {

	if policy.ReadOnly == false {

		if len(operations) != 0 {

			max := policy.MaxOperations
			if max <= 0 {
				max = 32
			}
			if len(operations) <= max {

				allowed := make(map[string]bool, len(policy.AllowWriteKinds))
				for _, kind := range policy.AllowWriteKinds {

					allowed[kind] = true
				}
				seen := make(map[string]bool, len(operations))
				for i, operation := range operations {

					if operation.ID != "" {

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

					} else {
						return reject("invalid_operation", fmt.Sprintf("operation %d has no id", i))

					}

				}
				return nil

			} else {
				return reject("batch_too_large", fmt.Sprintf("batch has %d operations; limit is %d", len(operations), max))

			}

		} else {
			return reject("empty_batch", "a write must contain at least one operation")

		}
	} else {
		return reject("forbidden", "principal has a read-only policy")
	}

}
