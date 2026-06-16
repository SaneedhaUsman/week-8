package controllers

import (
	"net/http"
	"strconv"
	"week-8/database"
	"week-8/services"
	"week-8/utils"

	"github.com/gin-gonic/gin"
)

type AdminController struct {
	userService *services.UserService
}

func NewAdminController() *AdminController {
	return &AdminController{
		userService: services.NewUserService(database.DB),
	}
}

func (ctrl *AdminController) Dashboard(c *gin.Context) {
	stats, err := ctrl.userService.GetDashboardStats()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, "Failed to load dashboard", err.Error())
		return
	}

	c.HTML(http.StatusOK, "admin/dashboard.html", gin.H{
		"title":         "Admin Dashboard",
		"total_users":   stats["total_users"],
		"active_users":  stats["active_users"],
		"blocked_users": stats["blocked_users"],
	})
}

func (ctrl *AdminController) ListUsers(c *gin.Context) {
	search := c.Query("search")
	users, err := ctrl.userService.GetAllUsers(search)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "admin/users.html", gin.H{
			"error": "Failed to load users",
			"title": "Manage Users",
		})
		return
	}

	c.HTML(http.StatusOK, "admin/users.html", gin.H{
		"title":  "Manage Users",
		"users":  users,
		"search": search,
	})
}

func (ctrl *AdminController) BlockUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", err.Error())
		return
	}

	if err := ctrl.userService.BlockUser(uint(id)); err != nil {
		utils.SendError(c, http.StatusBadRequest, "Failed to block user", err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, "User blocked successfully", nil)
}

func (ctrl *AdminController) UnblockUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid user ID", err.Error())
		return
	}

	if err := ctrl.userService.UnblockUser(uint(id)); err != nil {
		utils.SendError(c, http.StatusBadRequest, "Failed to unblock user", err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, "User unblocked successfully", nil)
}
