package proxmox

import (
	"fmt"
	"strconv"
	"strings"
)

// FlexInt accepts 1, "1", "" and null.
type FlexInt int64

func (f *FlexInt) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("FlexInt: cannot parse %s", data)
	}
	*f = FlexInt(n)
	return nil
}

// FlexBool accepts 0/1, "0"/"1" and true/false.
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	switch s {
	case "1", "true":
		*b = true
	case "0", "false", "", "null":
		*b = false
	default:
		return fmt.Errorf("FlexBool: cannot parse %s", data)
	}
	return nil
}