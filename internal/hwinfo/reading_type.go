package hwinfo

// ReadingType is the type of a reading as HWiNFO tells it: the value of
// SENSOR_READING_TYPE in hwisenssm2.h.
type ReadingType int

const (
	// ReadingTypeNone no type
	ReadingTypeNone ReadingType = iota
	// ReadingTypeTemp temperature in celsius
	ReadingTypeTemp
	// ReadingTypeVolt voltage
	ReadingTypeVolt
	// ReadingTypeFan RPM
	ReadingTypeFan
	// ReadingTypeCurrent amps
	ReadingTypeCurrent
	// ReadingTypePower watts
	ReadingTypePower
	// ReadingTypeClock Mhz
	ReadingTypeClock
	// ReadingTypeUsage e.g. MBs
	ReadingTypeUsage
	// ReadingTypeOther other
	ReadingTypeOther
)

var readingTypeNames = [...]string{"None", "Temp", "Volt", "Fan", "Current", "Power", "Clock", "Usage", "Other"}

// ListedReadingType is a reading type a Global Threshold can be limited to:
// the name the threshold stores and a reading carries, and the label the
// Settings inspector shows.
type ListedReadingType struct {
	Name  string
	Label string
}

// ReadingTypes are the reading types of HWiNFO in the order the Settings
// inspector lists them. The names are the ones Global Thresholds have stored
// since they exist. "None" is not among them: the inspector never offered it.
var ReadingTypes = []ListedReadingType{
	{Name: "Temp", Label: "Temperature"},
	{Name: "Volt", Label: "Voltage"},
	{Name: "Fan", Label: "Fan"},
	{Name: "Current", Label: "Current"},
	{Name: "Power", Label: "Power"},
	{Name: "Clock", Label: "Clock"},
	{Name: "Usage", Label: "Usage"},
	{Name: "Other", Label: "Other"},
}

// TypeName is the name a Global Threshold compares with. A reading without a
// type keeps "None", which no stored threshold carries, so it gets the
// thresholds for all types only. A value the header does not know is "Other".
func (t ReadingType) TypeName() string {
	if t < 0 || int(t) >= len(readingTypeNames) {
		return "Other"
	}
	return readingTypeNames[t]
}

// String is the type as the bridge tells it as the text of the source.
func (t ReadingType) String() string {
	return t.TypeName()
}

// ReadingTypeNameOf is TypeName for a type given as text, as the mock bridge
// has it. A text that names no type is "Other".
func ReadingTypeNameOf(text string) string {
	for _, name := range readingTypeNames {
		if name == text {
			return name
		}
	}
	return "Other"
}
