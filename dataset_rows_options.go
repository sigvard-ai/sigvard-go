package sigvard

// DatasetRowsOptions is a read of a dataset's rows (Datasets.Rows): a search, a sort, the first row and the page size.
type DatasetRowsOptions struct {
	// Search keeps the rows that hold these words.
	Search string
	// Sort names the column the rows are sorted by.
	Sort string
	// Desc sorts from the largest.
	Desc bool
	// Offset is the first row to read. Default 0.
	Offset int
	// Limit is the rows per page. Default 100.
	Limit int
}
