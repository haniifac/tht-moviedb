package error

const (
	UNKOWN Code = iota
	DUPLICATED_SAVE
	UNAVAILABLE_IN_COUNTRY
	NOT_SAVED
)

type Code int

var codeName = map[Code]string{
	DUPLICATED_SAVE:        "DUPLICATED_SAVE",
	UNAVAILABLE_IN_COUNTRY: "UNAVAILABLE_IN_COUNTRY",
	NOT_SAVED:              "NOT_SAVED",
	UNKOWN:                 "UNKOWN",
}

func (c Code) String() string {
	return codeName[c]
}
