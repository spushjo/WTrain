package model

// Exercise is a catalogue entry: how an exercise is done and counted; name_key keeps names unique per user (I-04).
type Exercise struct {
	ID           string `gorm:"primaryKey"`
	UserID       string
	Name         string
	NameKey      string
	Laterality   string
	Measure      string
	LoadMode     string
	DefaultSets  int
	DefaultRestS int `gorm:"column:default_rest_s"`
	ArchivedAtMs *int64
	CreatedAtMs  int64
	UpdatedAtMs  int64
}
