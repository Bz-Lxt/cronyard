package types

// Spec is the parsed form of a schedule. It is the value the schedule
// package produces and the engine consults.
type Spec struct {
	Kind     string `json:"kind"`
	Expr     string `json:"expr"`
	Interval int64  `json:"interval,omitempty"`
	Minute   uint64 `json:"minute,omitempty"`
	Hour     uint64 `json:"hour,omitempty"`
	Dom      uint64 `json:"dom,omitempty"`
	Month    uint64 `json:"month,omitempty"`
	Dow      uint64 `json:"dow,omitempty"`
	DomStar  bool   `json:"dom_star,omitempty"`
	DowStar  bool   `json:"dow_star,omitempty"`
}

// CloneSpec returns a value copy of a spec.
func CloneSpec(s Spec) Spec { return s }

// IsEvery reports whether a spec describes a fixed interval.
func (s Spec) IsEvery() bool { return s.Kind == SpecEvery && s.Interval > 0 }

// IsCron reports whether a spec describes a 5-field cron expression.
func (s Spec) IsCron() bool { return s.Kind == SpecCron }

// IsOnce reports whether a spec fires exactly once at the next window.
func (s Spec) IsOnce() bool { return s.Kind == SpecOnce }
