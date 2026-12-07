package humanize

import "fmt"

const (
	KB = 1024
	MB = KB * 1024
	GB = MB * 1024
	TB = GB * 1024
	PB = TB * 1024
	EB = PB * 1024
)

// Bytes formats a byte count in the most appropriate unit.
func Bytes(b int64) string {
	switch {
	case b >= PB:
		return fmt.Sprintf("%.2f PiB", float64(b)/float64(PB))
	case b >= TB:
		return fmt.Sprintf("%.2f TiB", float64(b)/float64(TB))
	case b >= GB:
		return fmt.Sprintf("%.2f GiB", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.2f MiB", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.2f KiB", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// SpeedBytesPerSec formats a byte count in the most appropriate unit per second.
func SpeedBytesPerSec(b int64) string {
	switch {
	case b >= TB:
		return fmt.Sprintf("%.2f TB/s", float64(b)/float64(TB))
	case b >= GB:
		return fmt.Sprintf("%.2f GB/s", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.2f MB/s", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.2f KB/s", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%d B/s", b)
	}
}
