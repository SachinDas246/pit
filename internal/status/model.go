package status

// Status represents a workflow status with ordering
type Status struct {
	Name      string `json:"name"`
	Order     int    `json:"order"`
	IsDefault bool   `json:"is_default,omitempty"`
}

// StatusList represents an ordered list of statuses for a project
type StatusList struct {
	Statuses []*Status `json:"statuses"`
}

// NewStatus creates a new status
func NewStatus(name string, order int) *Status {
	return &Status{
		Name:      name,
		Order:     order,
		IsDefault: false,
	}
}

// DefaultStatuses returns the default status list (pending is default, done)
func DefaultStatuses() []*Status {
	return []*Status{
		{Name: "pending", Order: 0, IsDefault: true},
		{Name: "done", Order: 1, IsDefault: false},
	}
}
