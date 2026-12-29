package model

type Process struct {
	PID        int32  `json:"pid"`
	PPID       int32  `json:"ppid"`
	Name       string `json:"name"`
	Executable string `json:"executable"`
	Username   string `json:"username"`
	StartTime  string `json:"start_time"`
	Status     string `json:"status"`
	Warning    string `json:"warning,omitempty"`
}

type Connection struct {
	Protocol    string `json:"protocol"`
	LocalIP     string `json:"local_ip"`
	LocalPort   uint32 `json:"local_port"`
	RemoteIP    string `json:"remote_ip"`
	RemotePort  uint32 `json:"remote_port"`
	State       string `json:"state"`
	PID         int32  `json:"pid"`
	ProcessName string `json:"process_name"`
	Warning     string `json:"warning,omitempty"`
}

type FileMetadata struct {
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	SHA256       string `json:"sha256"`
	ModifiedTime string `json:"modified_time"`
	Mode         string `json:"mode"`
}
