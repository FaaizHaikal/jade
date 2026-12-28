package download

import (
	"fmt"
	"strings"
)

// extracts the total resource size from Content-Range
func ParseContentRange(value string) (int64, error) {
	var start, end, total int64

	n, err := fmt.Sscanf(strings.TrimSpace(value), "bytes %d-%d/%d",
		&start, &end, &total)

	if err != nil || n != 3 {
		return 0, fmt.Errorf("malformed Content-Range: %q", value)
	}

	if start != 0 || end != 0 || total <= 0 {
		return 0, fmt.Errorf("invalid probe Content-Range: %q", value)
	}

	return total, nil
}
