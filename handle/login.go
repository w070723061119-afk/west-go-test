package handle

import (
	"Memo/config"
	"Memo/middleware"
	"Memo/model"
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

func RegisterHandler(ctx context.Context, c *app.RequestContext) {
	var user model.User

	err := c.Bind(&user)
	if err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}
	hashedPassword, err := middleware.HashPassword(user.Password)
	if err != nil {
		c.JSON(500, map[string]string{"error": "Error hashing password"})
		return
	}
	user.Password = hashedPassword
	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(500, map[string]string{"error": "Error creating user"})
		return
	}
	c.JSON(200, map[string]interface{}{
		"message": "User registered successfully",
		"user_id": user.ID,
	})

}
