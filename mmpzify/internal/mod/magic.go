package mod

import (
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

const (
	magicOffset = 0x438
	maxChannels = 32
)

func detectChannels(magic []byte, opts Options) (int, []diag.Diagnostic, error) {
	if opts.AssumeChannels != 0 {
		if opts.AssumeChannels < 1 || opts.AssumeChannels > maxChannels {
			return badChannels(opts.AssumeChannels, 0)
		}
		return opts.AssumeChannels, nil, nil
	}
	return channelsFromMagic(magic)
}

func channelsFromMagic(magic []byte) (int, []diag.Diagnostic, error) {
	if len(magic) != 4 || !printableMagic(magic) {
		return unsupportedLayout()
	}

	switch string(magic) {
	case "M.K.", "M!K!", "M&K!", "N.T.", "4CHN", "FLT4":
		return 4, nil, nil
	case "6CHN":
		return 6, nil, nil
	case "8CHN", "CD81", "OKTA", "OCTA":
		return 8, nil, nil
	case "FLT8":
		return unsupportedLayout()
	case "TDZ1":
		return 1, nil, nil
	case "TDZ2":
		return 2, nil, nil
	case "TDZ3":
		return 3, nil, nil
	}

	if channels, ok, invalid := xchnChannels(magic); ok {
		return channels, nil, nil
	} else if invalid {
		return badChannels(channels, magicOffset)
	}

	return badMagic(magic)
}

func xchnChannels(magic []byte) (channels int, ok bool, invalid bool) {
	if magic[1] == 'C' && magic[2] == 'H' && magic[3] == 'N' && magic[0] >= '1' && magic[0] <= '9' {
		return int(magic[0] - '0'), true, false
	}

	if magic[2] != 'C' || (magic[3] != 'H' && magic[3] != 'N') {
		return 0, false, false
	}
	if magic[0] < '0' || magic[0] > '9' || magic[1] < '0' || magic[1] > '9' {
		return 0, false, false
	}

	channels = int(magic[0]-'0')*10 + int(magic[1]-'0')
	if channels < 1 || channels > maxChannels {
		return channels, false, true
	}
	return channels, true, false
}

func printableMagic(magic []byte) bool {
	for _, b := range magic {
		if b < 0x20 || b > 0x7E {
			return false
		}
	}
	return true
}

func badChannels(channels, offset int) (int, []diag.Diagnostic, error) {
	message := fmt.Sprintf("channel count %d outside 1..%d", channels, maxChannels)
	return 0, []diag.Diagnostic{{
		Code:     "E_BAD_CHANNELS",
		Severity: diag.Error,
		Message:  message,
		Context:  diag.Context{ByteOffset: offset},
	}}, fmt.Errorf("%s", message)
}

func badMagic(magic []byte) (int, []diag.Diagnostic, error) {
	message := fmt.Sprintf("unknown MOD magic %q", string(magic))
	return 0, []diag.Diagnostic{{
		Code:     "E_BAD_MAGIC",
		Severity: diag.Error,
		Message:  message,
		Context:  diag.Context{ByteOffset: magicOffset},
	}}, fmt.Errorf("%s", message)
}

func unsupportedLayout() (int, []diag.Diagnostic, error) {
	message := "unsupported MOD layout"
	return 0, []diag.Diagnostic{{
		Code:     "E_UNSUPPORTED_LAYOUT",
		Severity: diag.Error,
		Message:  message,
		Context:  diag.Context{ByteOffset: magicOffset},
	}}, fmt.Errorf("%s", message)
}
