package a2a

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

// jcsCanonical serialises v according to RFC 8785 (JSON Canonicalization
// Scheme): UTF-8, no insignificant whitespace, object keys sorted
// lexicographically by UTF-16 code units, and no HTML character escaping.
func jcsCanonical(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var parsed any
	if err := dec.Decode(&parsed); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeJCS(&buf, parsed); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeJCS(buf *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		buf.WriteString(strconv.FormatBool(x))
	case json.Number:
		return writeJCSNumber(buf, x)
	case string:
		writeJCSString(buf, x)
	case []any:
		return writeJCSArray(buf, x)
	case map[string]any:
		return writeJCSObject(buf, x)
	default:
		return fmt.Errorf("jcs: unsupported JSON value %T", v)
	}
	return nil
}

func writeJCSNumber(buf *bytes.Buffer, n json.Number) error {
	f, err := n.Float64()
	if err != nil {
		return err
	}
	if f == 0 {
		buf.WriteByte('0')
		return nil
	}
	buf.WriteString(strconv.FormatFloat(f, 'g', -1, 64))
	return nil
}

func writeJCSString(buf *bytes.Buffer, s string) {
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) //nolint:errcheck // bytes.Buffer Write never errors
	// Trim trailing newline added by json.Encoder.Encode.
	if b := buf.Bytes(); len(b) > 0 && b[len(b)-1] == '\n' {
		buf.Truncate(len(b) - 1)
	}
}

func writeJCSArray(buf *bytes.Buffer, arr []any) error {
	buf.WriteByte('[')
	for i, elem := range arr {
		if i > 0 {
			buf.WriteByte(',')
		}
		if err := writeJCS(buf, elem); err != nil {
			return err
		}
	}
	buf.WriteByte(']')
	return nil
}

func writeJCSObject(buf *bytes.Buffer, obj map[string]any) error {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	buf.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		writeJCSString(buf, k)
		buf.WriteByte(':')
		if err := writeJCS(buf, obj[k]); err != nil {
			return err
		}
	}
	buf.WriteByte('}')
	return nil
}
