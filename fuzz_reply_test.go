package i400

import "testing"

// FuzzReplyParsers feeds arbitrary bytes to every parser of server replies.
// A corrupt or hostile reply must give an error, never a panic or an
// unbounded allocation.
func FuzzReplyParsers(f *testing.F) {
	for _, seed := range [][]byte{nil, make([]byte, 8), make([]byte, 64), {0, 0, 0, 40, 0xE0, 0x04}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		info := &SystemInfo{}
		_, _, _ = readReplyEnvelope(data)
		_ = parseServerAttributesPayload(data, info)
		_ = parseServerAttributesBlock(data, info)
		_, _ = parsePackageInfo(data, 37)
		_, _ = parseSQLDAFormat(data, 37)
		_, _ = parseDescribePayload(data)
		_ = parseExtendedColumnDescriptors(data, &resultSetMeta{})
		_ = parseSuperExtendedDataFormat(data, &resultSetMeta{})
		_, _ = parseFetchPayload(data)
		_, _ = parseOriginalResultDataPayload(data)
		_, _ = parseResultDataPayload(data)
		_, _ = parseSQLCAFromPayload(data)
		_, _ = parseParameterMarkerFormatFromPayload(data)
		_, _ = parseOriginalParameterMarkerFormat(data)
		_, _ = parseExtendedParameterMarkerFormat(data)
		_, _ = parseSuperExtendedParameterMarkerFormat(data)
		_, _ = parseCurrentLobLengthFromPayload(data)
		_, _ = parseLobDataFromPayload(data)
		_, _ = parseSQLMessageText(data)
	})
}
