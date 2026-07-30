package api

import (
	"fmt"
	"net/http"
	"quizer-web/internal/database"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAllQuizzes(context *gin.Context) {
	response, err := database.GetAllQuizzes()
	if err != nil {
		context.AbortWithStatus(http.StatusInternalServerError)
		// TODO: Logging needed
		return
	}
	context.IndentedJSON(http.StatusOK, response)
}

func GetQuizById(context *gin.Context) {
	idStr := context.Param("id") // "/quizzes/:id", ex. "localhost:8080/quizzes/5"

	id, err := strconv.Atoi(idStr)
	if err != nil {
		context.AbortWithStatus(http.StatusBadRequest)
		println("GetQuizById: Expected an integer request, got", idStr)
		return
	}

	response, err := database.GetQuizByID(id)
	if err != nil {
		context.AbortWithStatus(http.StatusInternalServerError)
		println("GetQuizById: Database query error: ", err.Error())
		return
	}

	context.IndentedJSON(http.StatusOK, response)
}

type quizSearchQueries struct {
	Id          int    `form:"id,default=-1"`
	Name        string `form:"name"`
	Description string `form:"description"`
	Author      int    `form:"author,default=-1"`
}

func SearchQuizzesExactly(context *gin.Context) {
	var queries quizSearchQueries

	if err := context.ShouldBindQuery(&queries); err != nil {
		context.AbortWithStatus(http.StatusBadRequest)
		fmt.Println("SearchQuizzesExactly: Could not bind queries. Error:", err.Error())
		return
	}

	var keys []string
	var values []any

	if queries.Id != -1 {
		keys = append(keys, "id")
		values = append(values, queries.Id)
	}
	if queries.Name != "" {
		keys = append(keys, "name")
		values = append(values, queries.Name)
	}
	if queries.Description != "" {
		keys = append(keys, "description")
		values = append(values, queries.Description)
	}
	if queries.Author != -1 {
		keys = append(keys, "author")
		values = append(values, queries.Author)
	}
	if len(keys) == 0 {
		context.AbortWithStatus(http.StatusBadRequest)
		fmt.Println("SearchQuizzesExactly: No valid search parameters provided.")
		return
	}

	fmt.Println("SearchQuizzesExactly: Searching quizzes with parameters:", keys, values)
	response, err := database.SearchQuizzesExact(keys, values)
	if err != nil {
		context.AbortWithStatus(http.StatusInternalServerError)
		fmt.Println("SearchQuizzesExactly: Database query error: ", err.Error())
		return
	}

	context.IndentedJSON(http.StatusOK, response)
}
