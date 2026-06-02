package database

func CreateQuiz(name string, description string, author int) (int, error) {
	return insert(
		allDatabases.quizDatabase,
		"quizzes",
		[]string{"name", "description", "author"},
		[]any{name, description, author},
	)
	// TODO Add error handling here? Or let the downstream function handle it?
}

func EditQuiz(quizID int, name *string, description *string, author *int) error {
	var columns []string
	var values []any

	if name != nil {
		columns = append(columns, "name")
		values = append(values, name)
	}
	if description != nil {
		columns = append(columns, "description")
		values = append(values, description)
	}
	if author != nil {
		columns = append(columns, "author")
		values = append(values, author)
	}

	return update(
		allDatabases.quizDatabase,
		"quizzes",
		quizID,
		columns,
		values,
	)
}
