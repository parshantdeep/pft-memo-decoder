package decoder

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// Known MemoType values (hex-encoded UTF-8).
const (
	MemoTypePFPtr = "70662e707472" // "pf.ptr"
)

// Known MemoFormat values (hex-encoded UTF-8).
const (
	MemoFormatV4 = "7634" // "v4"
)

// Target enum for protobuf field 2.
var targetNames = map[uint64]string{
	1: "evidence",
	2: "verification",
}

// Kind enum for protobuf field 3.
var kindNames = map[uint64]string{
	1: "url",
	2: "text",
	3: "evidence",
	4: "verification_response",
}

// ProtobufField represents a single decoded protobuf field.
type ProtobufField struct {
	FieldNumber int    `json:"field_number"`
	WireType    int    `json:"wire_type"`
	Varint      uint64 `json:"varint,omitempty"`
	Bytes       []byte `json:"-"`
	String      string `json:"string,omitempty"`
}

// PFPointer represents a decoded Post Fiat pointer from memo data.
type PFPointer struct {
	CID           string `json:"cid,omitempty"`
	Target        uint64 `json:"target,omitempty"`
	TargetName    string `json:"target_name,omitempty"`
	Kind          uint64 `json:"kind,omitempty"`
	KindName      string `json:"kind_name,omitempty"`
	SchemaVersion uint64 `json:"schema_version,omitempty"`
	Flags         uint64 `json:"flags,omitempty"`
	// RawFields captures any fields not in the known set.
	RawFields []ProtobufField `json:"raw_fields,omitempty"`
}

// DecodedMemo is the full decoded memo structure.
type DecodedMemo struct {
	MemoType       string     `json:"memo_type"`
	MemoTypeText   string     `json:"memo_type_text"`
	MemoFormat     string     `json:"memo_format"`
	MemoFormatText string     `json:"memo_format_text"`
	MemoData       string     `json:"memo_data"`
	Pointer        *PFPointer `json:"pointer,omitempty"`
	Error          string     `json:"error,omitempty"`
}

// DecodeHexString decodes a hex string to its UTF-8 text.
func DecodeHexString(h string) string {
	b, err := hex.DecodeString(h)
	if err != nil {
		return ""
	}
	return string(b)
}

// decodeVarint reads a protobuf varint from data starting at offset.
// Returns the value and the new offset, or an error.
func decodeVarint(data []byte, offset int) (uint64, int, error) {
	var val uint64
	var shift uint
	for offset < len(data) {
		b := data[offset]
		val |= uint64(b&0x7F) << shift
		shift += 7
		offset++
		if b < 0x80 {
			return val, offset, nil
		}
		if shift >= 64 {
			return 0, offset, fmt.Errorf("varint too long at offset %d", offset)
		}
	}
	return 0, offset, fmt.Errorf("unexpected end of data reading varint")
}

// DecodeProtobuf decodes raw protobuf wire-format bytes into a list of fields.
// It handles wire type 0 (varint) and wire type 2 (length-delimited).
// Unknown wire types cause decoding to stop (remaining bytes are ignored).
func DecodeProtobuf(data []byte) ([]ProtobufField, error) {
	var fields []ProtobufField
	offset := 0

	for offset < len(data) {
		if offset >= len(data) {
			break
		}

		// Read the tag byte(s) as a varint.
		tagVal, newOffset, err := decodeVarint(data, offset)
		if err != nil {
			// If we already have some fields, return them with a note.
			if len(fields) > 0 {
				return fields, nil
			}
			return nil, fmt.Errorf("failed to read tag at offset %d: %w", offset, err)
		}
		offset = newOffset

		fieldNumber := int(tagVal >> 3)
		wireType := int(tagVal & 0x07)

		if fieldNumber == 0 {
			// Field 0 is reserved/invalid in protobuf; stop parsing.
			break
		}

		switch wireType {
		case 0: // Varint
			val, newOff, err := decodeVarint(data, offset)
			if err != nil {
				if len(fields) > 0 {
					return fields, nil
				}
				return nil, fmt.Errorf("failed to read varint for field %d at offset %d: %w", fieldNumber, offset, err)
			}
			offset = newOff
			fields = append(fields, ProtobufField{
				FieldNumber: fieldNumber,
				WireType:    wireType,
				Varint:      val,
			})

		case 2: // Length-delimited
			length, newOff, err := decodeVarint(data, offset)
			if err != nil {
				if len(fields) > 0 {
					return fields, nil
				}
				return nil, fmt.Errorf("failed to read length for field %d at offset %d: %w", fieldNumber, offset, err)
			}
			offset = newOff
			if offset+int(length) > len(data) {
				// Not enough data; return what we have.
				if len(fields) > 0 {
					return fields, nil
				}
				return nil, fmt.Errorf("field %d length %d exceeds data bounds at offset %d", fieldNumber, length, offset)
			}
			payload := make([]byte, length)
			copy(payload, data[offset:offset+int(length)])
			offset += int(length)

			str := ""
			if isValidUTF8Printable(payload) {
				str = string(payload)
			}

			fields = append(fields, ProtobufField{
				FieldNumber: fieldNumber,
				WireType:    wireType,
				Bytes:       payload,
				String:      str,
			})

		case 1: // 64-bit fixed
			if offset+8 > len(data) {
				return fields, nil
			}
			offset += 8
			fields = append(fields, ProtobufField{
				FieldNumber: fieldNumber,
				WireType:    wireType,
			})

		case 5: // 32-bit fixed
			if offset+4 > len(data) {
				return fields, nil
			}
			offset += 4
			fields = append(fields, ProtobufField{
				FieldNumber: fieldNumber,
				WireType:    wireType,
			})

		default:
			// Wire types 3, 4, 6, 7 are either deprecated or invalid.
			// Stop parsing; return what we have.
			return fields, nil
		}
	}

	return fields, nil
}

// isValidUTF8Printable checks if bytes are valid printable UTF-8 text.
func isValidUTF8Printable(b []byte) bool {
	for _, c := range b {
		if c < 0x20 && c != '\n' && c != '\r' && c != '\t' {
			return false
		}
	}
	return true
}

// DecodePFPointer interprets protobuf fields as a Post Fiat pointer.
func DecodePFPointer(fields []ProtobufField) *PFPointer {
	ptr := &PFPointer{}

	knownFields := map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 8: true}

	for _, f := range fields {
		switch f.FieldNumber {
		case 1:
			if f.String != "" {
				ptr.CID = f.String
			} else if len(f.Bytes) > 0 {
				ptr.CID = string(f.Bytes)
			}
		case 2:
			ptr.Target = f.Varint
			if name, ok := targetNames[f.Varint]; ok {
				ptr.TargetName = name
			}
		case 3:
			ptr.Kind = f.Varint
			if name, ok := kindNames[f.Varint]; ok {
				ptr.KindName = name
			}
		case 4:
			ptr.SchemaVersion = f.Varint
		case 5, 8:
			// Both field 5 (spec) and field 8 (observed) map to flags.
			ptr.Flags = f.Varint
		default:
			if !knownFields[f.FieldNumber] {
				ptr.RawFields = append(ptr.RawFields, f)
			}
		}
	}

	return ptr
}

// DecodeMemoDataHex takes a hex-encoded MemoData string and decodes it
// as a Post Fiat protobuf pointer.
func DecodeMemoDataHex(hexStr string) (*PFPointer, error) {
	// Clean the hex string.
	hexStr = strings.TrimSpace(hexStr)
	hexStr = strings.TrimPrefix(hexStr, "0x")

	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("invalid hex string: %w", err)
	}

	fields, err := DecodeProtobuf(data)
	if err != nil {
		return nil, fmt.Errorf("protobuf decode failed: %w", err)
	}

	if len(fields) == 0 {
		return nil, fmt.Errorf("no protobuf fields found in data")
	}

	ptr := DecodePFPointer(fields)
	return ptr, nil
}

// DecodeMemo decodes all three memo fields (type, format, data).
func DecodeMemo(memoTypeHex, memoFormatHex, memoDataHex string) *DecodedMemo {
	dm := &DecodedMemo{
		MemoType:       memoTypeHex,
		MemoTypeText:   DecodeHexString(memoTypeHex),
		MemoFormat:     memoFormatHex,
		MemoFormatText: DecodeHexString(memoFormatHex),
		MemoData:       memoDataHex,
	}

	// Only decode as PF pointer if the type matches.
	if strings.ToLower(memoTypeHex) == MemoTypePFPtr {
		ptr, err := DecodeMemoDataHex(memoDataHex)
		if err != nil {
			dm.Error = err.Error()
		} else {
			dm.Pointer = ptr
		}
	} else {
		// Try to decode anyway -- might still be protobuf.
		ptr, err := DecodeMemoDataHex(memoDataHex)
		if err != nil {
			// Not protobuf; just show the hex-decoded text if possible.
			dm.Error = "unknown memo type; attempted protobuf decode: " + err.Error()
		} else {
			dm.Pointer = ptr
		}
	}

	return dm
}

// FormatJSON returns a pretty-printed JSON string of the given value.
func FormatJSON(v interface{}) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
