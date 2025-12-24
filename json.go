package file

import (
	"encoding/json"
	"fmt"
	"os"
)

func ParseJson(f string, v interface{}) error {
	file, err := os.Open(f)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := json.NewDecoder(file).Decode(v); err != nil {
		return fmt.Errorf("parse %s: %s", f, err.Error())
	}
	return nil
}
