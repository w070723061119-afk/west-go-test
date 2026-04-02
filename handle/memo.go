package handle

import (
	"Memo/config"
	"Memo/model"
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/hertz-contrib/jwt"
	"gorm.io/gorm"
)

func MemoAdd(ctx context.Context, c *app.RequestContext) {
	// 先从上下文中获取 claims
	claims := jwt.ExtractClaims(ctx, c)
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		c.JSON(500, map[string]string{"error": "Failed to get user_id from claims"})
		return
	}

	var memo model.Memomessage
	// 使用 BindAndValidate 并检查错误
	if err := c.BindAndValidate(&memo); err != nil {
		c.JSON(400, map[string]interface{}{"error": "Invalid request", "detail": err.Error()})
		return
	}
	memo.UserID = uint(userIDFloat)
	err := config.DB.Create(&memo).Error
	if err != nil {
		c.JSON(500, map[string]interface{}{"error": "Error creating memo", "detail": err.Error(), "user_id": userIDFloat})
		return
	}
	c.JSON(200, map[string]string{"message": "Memo created successfully"})

}
func MemoList(ctx context.Context, c *app.RequestContext) {

	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	statusStr := c.Query("status")
	query := config.DB.Model(&model.Memomessage{})
	if statusStr != "" {
		status, err := strconv.Atoi(statusStr)
		if err == nil {
			query = query.Where("status = ?", status)
		}
	}

	// 5. 获取总数 (用于前端显示页码)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"status": 500,
			"msg":    "Error counting memos",
			"data":   nil,
		})
		return
	}
	var memos []model.Memomessage
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&memos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"status": 500,
			"msg":    "Error searching memos",
			"data":   nil,
		})
		return
	}
	var items []model.MemomessageResponse
	for _, m := range memos {
		// 增加浏览量
		newView := m.View + 1
		config.DB.Model(&m).Update("view", newView)

		items = append(items, model.MemomessageResponse{
			ID:        m.ID,
			Title:     m.Title,
			Context:   m.Context,
			View:      newView,
			Status:    m.Status,
			CreatedAt: m.CreatedAt.Unix(),
			StartTime: 0,
			EndTime:   0,
		})
	}

	// 6. 返回结果
	c.JSON(http.StatusOK, map[string]interface{}{
		"status": 200,
		"msg":    "ok",
		"data": map[string]interface{}{
			"items": items,
			"total": total,
		},
	})

}
func MemoListByWord(ctx context.Context, c *app.RequestContext) {

	// 1. 获取分页参数
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// 2. 获取关键词参数
	keyword := c.Query("keyword")

	// 3. 构建基础查询
	query := config.DB.Model(&model.Memomessage{})

	// 4. 关键词模糊查询
	// 如果关键词不为空，则添加 WHERE 条件
	if keyword != "" {
		// 使用 LIKE %keyword% 进行模糊匹配
		// 这里假设查询 Title 和 Context 两个字段，只要有一个包含关键词即可
		query = query.Where("title LIKE ? OR context LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 5. 获取总数 (用于前端显示页码)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"status": 500,
			"msg":    "Error counting memos",
			"data":   nil,
		})
		return
	}

	var memos []model.Memomessage
	// 6. 分页查询
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&memos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"status": 500,
			"msg":    "Error searching memos",
			"data":   nil,
		})
		return
	}

	var items []model.MemomessageResponse
	for _, m := range memos {
		// 增加浏览量
		newView := m.View + 1
		// 使用 UpdateColumn 跳过钩子直接更新，或者用 Update 也可以
		config.DB.Model(&m).Update("view", newView)

		items = append(items, model.MemomessageResponse{
			ID:        m.ID,
			Title:     m.Title,
			Context:   m.Context,
			View:      newView,
			Status:    m.Status,
			CreatedAt: m.CreatedAt.Unix(),
			StartTime: 0,
			EndTime:   0,
		})
	}

	// 7. 返回结果
	c.JSON(http.StatusOK, map[string]interface{}{
		"status": 200,
		"msg":    "ok",
		"data": map[string]interface{}{
			"items": items,
			"total": total,
		},
	})
}
func MemoSetup(ctx context.Context, c *app.RequestContext) {
	var id int
	var err error
	var uid uint
	claims := jwt.ExtractClaims(ctx, c)
	uid = uint(claims["user_id"].(float64))

	var memo model.Memomessage
	if id, err = strconv.Atoi(c.Param("id")); err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}
	if err := config.DB.Model(&model.Memomessage{}).Where("id = ?", id).First(&memo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, map[string]string{"error": "Memo not found"})
		} else {
			c.JSON(500, map[string]string{"error": "Error finding memo"})
		}
		return
	}
	if memo.UserID != uid {
		c.JSON(403, map[string]string{"error": "Unauthorized"})
		return
	}
	if err := config.DB.Model(&model.Memomessage{}).Where("id = ?", id).Update("status", 0).Error; err != nil {
		c.JSON(500, map[string]string{"error": "Error updating memo"})
		return
	}
	c.JSON(200, map[string]string{"message": "Memo updated successfully"})
}
func MemoSetdown(ctx context.Context, c *app.RequestContext) {
	var id int
	var err error
	var uid uint
	// 1. 获取当前登录用户的 ID
	claims := jwt.ExtractClaims(ctx, c)
	uid = uint(claims["user_id"].(float64))

	var memo *model.Memomessage

	// 2. 解析 ID 参数
	if id, err = strconv.Atoi(c.Param("id")); err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}

	// 3. 先查询文章是否存在 (只根据 ID 查，不校验用户 ID)
	// 注意：这里使用 First(&memo)，如果找不到会返回 ErrRecordNotFound
	if err := config.DB.Model(&model.Memomessage{}).Where("id = ?", id).First(&memo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 明确告诉前端：文章不存在
			c.JSON(404, map[string]string{"error": "Memo not found"})
		} else {
			// 真正的数据库错误
			c.JSON(500, map[string]string{"error": "Error finding memo"})
		}
		return
	}

	// 4. 在代码层面校验权限
	if memo.UserID != uid {
		// 文章存在但不是当前用户的，返回 403 禁止访问
		c.JSON(403, map[string]string{"error": "Unauthorized"})
		return
	}

	// 5. 权限校验通过，执行更新操作
	// 此时可以确定用户有权操作，直接更新状态为 1
	if err := config.DB.Model(&model.Memomessage{}).Where("id = ?", id).Where("user_id = ?", uid).Update("status", 1).Error; err != nil {
		c.JSON(500, map[string]string{"error": "Error updating memo"})
		return
	}

	c.JSON(200, map[string]string{"message": "Memo updated successfully"})
}
func MemoDelete(ctx context.Context, c *app.RequestContext) {
	var id int
	var err error
	var uid uint
	// 1. 获取当前用户 ID
	claims := jwt.ExtractClaims(ctx, c)
	uid = uint(claims["user_id"].(float64))

	var memo *model.Memomessage

	// 2. 解析 ID 参数
	if id, err = strconv.Atoi(c.Param("id")); err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}

	// 3. 先查询文章是否存在
	if err := config.DB.Model(&model.Memomessage{}).Where("id = ?", id).First(&memo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 文章不存在
			c.JSON(404, map[string]string{"error": "Memo not found"})
		} else {
			// 数据库查询错误
			c.JSON(500, map[string]string{"error": "Error finding memo"})
		}
		return
	}

	// 4. 校验权限（确保是文章作者）
	if memo.UserID != uid {
		c.JSON(403, map[string]string{"error": "Unauthorized"})
		return
	}

	// 5. 执行删除操作
	// 此时已经校验过权限，直接删除即可
	if err := config.DB.Delete(&model.Memomessage{}, "id = ?", id).Error; err != nil {
		c.JSON(500, map[string]string{"error": "Error deleting memo"})
		return
	}

	// 6. 删除成功
	c.JSON(200, map[string]string{"message": "Memo deleted successfully"})
}
