package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"fgo-addon/model"
)

// GET /api/admin/stats — 系统概览统计
func AdminStats(c *gin.Context) {
	var users, tokens, disabled int64
	model.DB.Model(&model.User{}).Count(&users)
	model.DB.Model(&model.Token{}).Count(&tokens)
	model.DB.Model(&model.User{}).Where("status = 2").Count(&disabled)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"msg":     "",
		"data": gin.H{
			"users":          users,
			"tokens":         tokens,
			"disabled_users": disabled,
		},
	})
}

// GET /api/admin/users?page=1&size=20&keyword= — 用户列表（分页+搜索）
func AdminListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	keyword := c.Query("keyword")

	q := model.DB.Model(&model.User{}).Order("id desc")
	if keyword != "" {
		q = q.Where("username LIKE ? OR display_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	q.Count(&total)

	var users []model.User
	q.Offset((page - 1) * size).Limit(size).Find(&users)

	items := make([]model.UserSafe, len(users))
	for i := range users {
		items[i] = users[i].Safe()
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"msg":     "",
		"data":    gin.H{"total": total, "items": items},
	})
}

type AdminUpdateUserRequest struct {
	Status *int `json:"status"` // 1=启用 2=禁用
	Role   *int `json:"role"`   // 1=用户 10=管理员 100=超级管理员
}

// PUT /api/admin/user/:id — 修改用户状态/角色
func AdminUpdateUser(c *gin.Context) {
	var req AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "msg": "参数错误"})
		return
	}
	var user model.User
	if err := model.DB.First(&user, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "msg": "用户不存在"})
		return
	}
	if req.Status != nil {
		user.Status = *req.Status
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if err := model.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "msg": "保存失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "msg": "", "data": user.Safe()})
}
