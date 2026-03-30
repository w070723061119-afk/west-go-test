package router

import (
	"github.com/cloudwego/hertz/pkg/app/server"
)

func InitRouter(r *server.Hertz) {
	// Initialize your routes here
	r.Post("/login", LoginHandler)
	r.Post("/register", RegisterHandler)
	memo := r.Group("/memo")
	memo.Use(AuthMiddleware()) // Apply authentication middleware to memo routes
	{
		memo.Post("/add", MemoAdd)
		memo.Get("/list", MemoList)
		memo.Get("/searchbyword/:word", MemoListByWord)
		memo.Post("/setup", MemoSetup)
		memo.Post("/setdown", MemoSetdown)
		memo.Delete("/delete", MemoDelete)
	}
}
