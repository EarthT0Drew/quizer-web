package database

func CreateQuiz(
	name string,
	description string,
	author int) (int, error) {

	return insert(
		allDatabases.quizDatabase,
		"quizzes",
		[]string{"name", "description", "author"},
		[]any{name, description, author},
	)
	// TODO Add error handling here? Or let the downstream function handle it?
}

func EditQuiz(
	quizID int,
	name *string,
	description *string,
	author *int) error {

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

func CreateQuestion(
	quizID int,
	position int,
	questionType string,
	prompt string,
	answer string,
	author int) (int, error) {

	return insert(
		allDatabases.quizDatabase,
		"questions",
		[]string{"quiz_id", "position", "type", "prompt", "answer", "author"},
		[]any{quizID, position, questionType, prompt, answer, author},
	)
}

func EditQuestion(
	questionID int,
	position *int,
	questionType *string,
	prompt *string,
	answer *string,
	author *int) error {

	var columns []string
	var values []any

	if position != nil {
		columns = append(columns, "position")
		values = append(values, position)
	}
	if questionType != nil {
		columns = append(columns, "type")
		values = append(values, questionType)
	}
	if prompt != nil {
		columns = append(columns, "prompt")
		values = append(values, prompt)
	}
	if answer != nil {
		columns = append(columns, "answer")
		values = append(values, answer)
	}
	if author != nil {
		columns = append(columns, "author")
		values = append(values, author)
	}

	return update(
		allDatabases.quizDatabase,
		"questions",
		questionID,
		columns,
		values,
	)
}

func CreateMCQAnswer(
	quizID int,
	questionID int,
	position int,
	text string,
	isCorrect bool,
	author int) (int, error) {

	return insert(
		allDatabases.quizDatabase,
		"mcq_answers",
		[]string{"quiz_id", "question_id", "position", "text", "is_correct", "author"},
		[]any{quizID, questionID, position, text, isCorrect, author},
	)
}

func EditMCQAnswer(
	answerID int,
	position *int,
	text *string,
	isCorrect *bool,
	author *int) error {

	var columns []string
	var values []any

	if position != nil {
		columns = append(columns, "position")
		values = append(values, position)
	}
	if text != nil {
		columns = append(columns, "text")
		values = append(values, text)
	}
	if isCorrect != nil {
		columns = append(columns, "is_correct")
		values = append(values, isCorrect)
	}
	if author != nil {
		columns = append(columns, "author")
		values = append(values, author)
	}

	return update(
		allDatabases.quizDatabase,
		"mcq_answers",
		answerID,
		columns,
		values,
	)
}
