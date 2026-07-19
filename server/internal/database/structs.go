package database

// Database responses, including the ID of an object.
type QuizResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	Author      int    `json:"author"`
}

type QuestionResponse struct {
	ID        int    `json:"id"`
	QuizID    int    `json:"quiz_id"`
	Position  int    `json:"position"`
	Type      string `json:"type"`
	Prompt    string `json:"prompt"`
	Answer    string `json:"answer"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Author    int    `json:"author"`
}

type MCQAnswerResponse struct {
	ID         int    `json:"id"`
	QuizID     int    `json:"quiz_id"`
	QuestionID int    `json:"question_id"`
	Position   int    `json:"position"`
	Text       string `json:"text"`
	IsCorrect  bool   `json:"is_correct"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	Author     int    `json:"author"`
}

// Database request objects, with no ID, to create new objects in the database.
type QuizCreator struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Author      int    `json:"author"`
}

type QuestionCreator struct {
	QuizID   int    `json:"quiz_id"`
	Position int    `json:"position"`
	Type     string `json:"type"`
	Prompt   string `json:"prompt"`
	Answer   string `json:"answer"`
	Author   int    `json:"author"`
}

type MCQAnswerCreator struct {
	QuizID     int    `json:"quiz_id"`
	QuestionID int    `json:"question_id"`
	Position   int    `json:"position"`
	Text       string `json:"text"`
	IsCorrect  bool   `json:"is_correct"`
	Author     int    `json:"author"`
}
