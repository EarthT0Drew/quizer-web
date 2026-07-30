package database

import (
	"database/sql"
	"fmt"
	"time"
)

func GetQuizByID(id int) (*QuizResponse, error) {
	row := allDatabases.quizDatabase.QueryRow("SELECT * FROM quizzes WHERE id = $1", id)
	return scanQuizRow(row)
}

func GetQuestionByID(id int) (*QuestionResponse, error) {
	row := allDatabases.quizDatabase.QueryRow("SELECT * FROM questions WHERE id = $1", id)
	return scanQuestionRow(row)
}

func GetMCQAnswerByID(id int) (*MCQAnswerResponse, error) {
	row := allDatabases.quizDatabase.QueryRow("SELECT * FROM mcq_answers WHERE id = $1", id)
	return scanMCQAnswerRow(row)
}

func SearchQuizzesExact(keys []string, values []any) (*[]QuizResponse, error) {
	var query string = "SELECT * FROM quizzes WHERE"

	for index, key := range keys {
		query = query + fmt.Sprintf(" %s = $%v", key, index+1) // "SELECT * FROM quizzes WHERE key1 = $1 AND key2 = $2 ..."
		if index < len(keys)-1 {
			query = query + " AND"
		}
	}

	rows, err := allDatabases.quizDatabase.Query(query, values...)
	if err != nil { // Handles query errors.
		return nil, err
	}
	return scanMultipleQuizzes(rows)
}

func SearchQuestionsExact(key string, value any) (*[]QuestionResponse, error) {
	rows, err := allDatabases.quizDatabase.Query(fmt.Sprintf("SELECT * FROM questions WHERE %s = $1", key), value)
	if err != nil { // Handles query errors.
		return nil, err
	}
	return scanMultipleQuestions(rows)
}

func SearchMCQAnswersExact(key string, value any) (*[]MCQAnswerResponse, error) {
	rows, err := allDatabases.quizDatabase.Query(fmt.Sprintf("SELECT * FROM mcq_answers WHERE %s = $1", key), value)
	if err != nil { // Handles query errors.
		return nil, err
	}
	return scanMultipleMCQAnswers(rows)
}

func GetAllQuizzes() (*[]QuizResponse, error) {
	rows, err := allDatabases.quizDatabase.Query("SELECT * FROM quizzes")
	if err != nil {
		return nil, err
	}
	return scanMultipleQuizzes(rows)
}

func GetAllQuestions() (*[]QuestionResponse, error) {
	rows, err := allDatabases.quizDatabase.Query("SELECT * FROM questions")
	if err != nil {
		return nil, err
	}
	return scanMultipleQuestions(rows)
}

func GetAllMCQAnswers() (*[]MCQAnswerResponse, error) {
	rows, err := allDatabases.quizDatabase.Query("SELECT * FROM mcq_answers")
	if err != nil {
		return nil, err
	}
	return scanMultipleMCQAnswers(rows)
}

// Allows the scan functions to accept both *sql.Row and *sql.Rows types.
type rowLike interface {
	Scan(dest ...any) error
}

func scanQuizRow(row rowLike) (*QuizResponse, error) {
	var returnedId int
	var name string
	var description string
	var createdAt time.Time
	var updatedAt time.Time
	var author int
	if err := row.Scan(&returnedId, &name, &description, &createdAt, &updatedAt, &author); err != nil {
		fmt.Println("Error scanning a quiz row: ", err)
		return nil, err
	}

	var quizResponse QuizResponse
	quizResponse.ID = returnedId
	quizResponse.Name = name
	quizResponse.Description = description
	quizResponse.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
	quizResponse.UpdatedAt = updatedAt.Format("2006-01-02 15:04:05")
	quizResponse.Author = author

	return &quizResponse, nil
}

func scanQuestionRow(row rowLike) (*QuestionResponse, error) {
	var returnedId int
	var quizId int
	var position int
	var questionType string
	var prompt string
	var answer string
	var createdAt time.Time
	var updatedAt time.Time
	var author int

	if err := row.Scan(&returnedId, &quizId, &position, &questionType, &prompt, &answer, &createdAt, &updatedAt, &author); err != nil {
		fmt.Println("Error scanning row: ", err)
		return nil, err
	}

	var questionResponse QuestionResponse
	questionResponse.ID = returnedId
	questionResponse.QuizID = quizId
	questionResponse.Position = position
	questionResponse.Type = questionType
	questionResponse.Prompt = prompt
	questionResponse.Answer = answer
	questionResponse.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
	questionResponse.UpdatedAt = updatedAt.Format("2006-01-02 15:04:05")
	questionResponse.Author = author

	return &questionResponse, nil
}

func scanMCQAnswerRow(row rowLike) (*MCQAnswerResponse, error) {
	var returnedId int
	var quizId int
	var questionId int
	var position int
	var text string
	var isCorrect bool
	var createdAt time.Time
	var updatedAt time.Time
	var author int

	if err := row.Scan(&returnedId, &quizId, &questionId, &position, &text, &isCorrect, &createdAt, &updatedAt, &author); err != nil {
		fmt.Println("Error scanning row: ", err)
		return nil, err
	}

	var mcqAnswerResponse MCQAnswerResponse
	mcqAnswerResponse.ID = returnedId
	mcqAnswerResponse.QuizID = quizId
	mcqAnswerResponse.QuestionID = questionId
	mcqAnswerResponse.Position = position
	mcqAnswerResponse.Text = text
	mcqAnswerResponse.IsCorrect = isCorrect
	mcqAnswerResponse.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
	mcqAnswerResponse.UpdatedAt = updatedAt.Format("2006-01-02 15:04:05")
	mcqAnswerResponse.Author = author

	return &mcqAnswerResponse, nil
}

func scanMultipleQuizzes(rows *sql.Rows) (*[]QuizResponse, error) {
	// Parse the rows and builds a QuizResponse array.
	var quizzes []QuizResponse
	for rows.Next() {
		quiz, err := scanQuizRow(rows)
		if err != nil { // Handles scan errors.
			return nil, err
		}
		quizzes = append(quizzes, *quiz)
	}
	if rows.Err() != nil { // Handles rows.Next() errors.
		return nil, rows.Err()
	}

	return &quizzes, nil
}

func scanMultipleQuestions(rows *sql.Rows) (*[]QuestionResponse, error) {
	// Parse the rows and builds a QuestionResponse array.
	var questions []QuestionResponse
	for rows.Next() {
		question, err := scanQuestionRow(rows)
		if err != nil { // Handles scan errors.
			return nil, err
		}
		questions = append(questions, *question)
	}
	if rows.Err() != nil { // Handles rows.Next() errors.
		return nil, rows.Err()
	}

	return &questions, nil
}

func scanMultipleMCQAnswers(rows *sql.Rows) (*[]MCQAnswerResponse, error) {
	// Parse the rows and builds a MCQAnswerResponse array.
	var mcqAnswers []MCQAnswerResponse
	for rows.Next() {
		mcqAnswer, err := scanMCQAnswerRow(rows)
		if err != nil { // Handles scan errors.
			return nil, err
		}
		mcqAnswers = append(mcqAnswers, *mcqAnswer)
	}
	if rows.Err() != nil { // Handles rows.Next() errors.
		return nil, rows.Err()
	}

	return &mcqAnswers, nil
}
