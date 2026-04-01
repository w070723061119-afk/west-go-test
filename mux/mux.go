package mux

import (
	"Memo/handle"
	"Memo/middleware"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func InitRouter(r *server.Hertz) {
	// Initialize your routes here
	middleware.InitJWT() // Initialize JWT middleware
	r.POST("/login", middleware.JwtMiddleware.LoginHandler)
	r.POST("/register", handle.RegisterHandler)
	memo := r.Group("/memo")
	memo.Use(middleware.JwtMiddleware.MiddlewareFunc()) // Apply authentication middleware to memo routes
	{
		memo.POST("/add", handle.MemoAdd)
		memo.GET("/list", handle.MemoList)
		memo.GET("/search", handle.MemoListByWord)
		memo.POST("/setup/:id", handle.MemoSetup)
		memo.POST("/setdown/:id", handle.MemoSetdown)
		memo.DELETE("/delete/:id", handle.MemoDelete)
	}
}
