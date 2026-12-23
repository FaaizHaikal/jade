package constant

type SortBy string

const (
	SortByEarliest SortBy = "earliest"
	SortByLatest   SortBy = "latest"
)

func (s SortBy) Valid() bool {
	return s == SortByEarliest || s == SortByLatest
}
