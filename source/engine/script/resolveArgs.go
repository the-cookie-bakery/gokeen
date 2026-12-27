package script

import "fmt"
import "sort"
import "strings"

// resolveArgs substitutes typed references like "$x" and inline "${x}"
// placeholders from event arguments.
func resolveArgs(args Args, source Args) Args {

	if args != nil {

		for key, value := range args {

			text, is_string := value.(string)
			if is_string == false {

				continue
			}

			if strings.HasPrefix(text, "$") && strings.HasPrefix(text, "${") == false {

				ref := strings.TrimPrefix(text, "$")
				if replacement, ok := source[ref]; ok == true {

					args[key] = replacement
				}

				continue

			}

			if strings.Contains(text, "$") == true {

				refs := make([]string, 0, len(source))
				for ref := range source {

					refs = append(refs, ref)
				}
				sort.Slice(refs, func(i, j int) bool { return len(refs[i]) > len(refs[j]) })
				for _, ref := range refs {

					replacement := fmt.Sprintf("%v", source[ref])
					text = strings.ReplaceAll(text, "${"+ref+"}", replacement)
					text = strings.ReplaceAll(text, "$"+ref, replacement)

				}

				args[key] = text

			}

		}

		return args

	} else {
		return nil
	}

}
