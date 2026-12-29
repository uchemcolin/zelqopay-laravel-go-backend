// JSON helpers keep handler responses consistent.
package actions

import "encoding/json"

func jsonDecode(raw []byte, dest any) error {
	return json.Unmarshal(raw, dest)
}
