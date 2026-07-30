package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func SetUpRouter() *gin.Engine {
	router := gin.Default()
	if router == nil {
		fmt.Println("Router did not set up correctly.")
	}

	router.Handle("GET", "/quizzes", GetAllQuizzes)
	router.Handle("GET", "/quizzes/:id", GetQuizById)
	router.Handle("GET", "/quizzes/search", SearchQuizzesExactly)

	return router
}

func RunAPI(router *gin.Engine) { router.Run(":8080") } // TODO set up custom ports n' stuff
