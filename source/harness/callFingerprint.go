package harness

import "crypto/sha256"
import "encoding/hex"

func callFingerprint(principal PrincipalID, call Call) string {

	hash := sha256.New()
	hash.Write([]byte(principal))
	hash.Write([]byte{0})
	hash.Write([]byte(call.Tool))
	hash.Write([]byte{0})
	hash.Write(call.Args)
	return hex.EncodeToString(hash.Sum(nil))

}
