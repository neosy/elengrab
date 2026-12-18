package tablenames

const (
	Shares = "shares"
)

var tableNames = []string{
	Shares,
}

func TableNames() []string {
	return tableNames
}
