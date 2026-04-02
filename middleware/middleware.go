package middleware

import (
	"Memo/config"
	"Memo/model"
	"context"
	"errors"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/hertz-contrib/jwt"
	"golang.org/x/crypto/bcrypt"
)

var JwtMiddleware *jwt.HertzJWTMiddleware

func HashPassword(pwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost) //这个哈希值需要后期用来对比,不作为明文来存储,需要解密
	return string(hash), err

}
func CheckPassword(pwd string, hash string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd)); err != nil {
		return false
	}
	return true
}
func loginAuth(ctx context.Context, c *app.RequestContext) (interface{}, error) {
	// 1. 获取参数
	var user model.User
	var kuser model.User
	if err := c.BindAndValidate(&user); err != nil {
		return nil, err
	}

	if err := config.DB.Where("username = ?", user.Username).First(&kuser).Error; err != nil {
		return nil, err
	}
	if !CheckPassword(user.Password, kuser.Password) {
		return nil, errors.New("密码错误")
	}
	return &kuser, nil
}
func jwttoken(data interface{}) jwt.MapClaims {
	var user *model.User
	var ok bool
	user, ok = data.(*model.User)
	if !ok {
		return jwt.MapClaims{}
	}
	return jwt.MapClaims{
		"username": user.Username,
		"user_id":  user.ID,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}
}

func identityHandler(c context.Context, ctx *app.RequestContext) interface{} {

	claims := jwt.ExtractClaims(c, ctx)
	username, ok := claims["username"].(string)
	if !ok {
		return &model.User{}
	}
	// user_id 在 JWT 中是 float64 类型，需要转换
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return &model.User{Username: username}
	}
	return &model.User{
		Username: username,
		ID:       uint(userIDFloat),
	}
}

// unauthorizedFunc 处理认证失败的情况
func unauthorizedFunc(c context.Context, ctx *app.RequestContext, code int, message string) {
	ctx.JSON(code, utils.H{
		"msg": message,
	})
}

func InitJWT() {
	var err error
	JwtMiddleware, err = jwt.New(&jwt.HertzJWTMiddleware{
		Key:         []byte("secret key"),
		Timeout:     time.Hour,
		MaxRefresh:  time.Hour,
		IdentityKey: "username",

		Authenticator: loginAuth,

		// 2. 生成 Token 载荷函数
		PayloadFunc: jwttoken,

		// 3. 身份解析函数（可选，用于在 Handler 中获取当前用户）
		IdentityHandler: identityHandler,

		// 4. 认证失败处理函数
		Unauthorized: unauthorizedFunc,
	})
	if err != nil {
		panic("JWT Error:" + err.Error())
	}
}
