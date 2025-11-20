package internal

import "encoding/json"

func PrettyStruct(subject any) string {
	json, err := json.MarshalIndent(subject, "", "  ")
	if err != nil {
		return "*unable to prettify struct*"
	}
	return string(json)
}
