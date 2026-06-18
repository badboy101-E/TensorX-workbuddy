package user

import (
	"fmt"

	"api-gateway/internal/database"
	"api-gateway/internal/models"
	"api-gateway/internal/service/auth"
)

// Register 用户注册
func Register(username, email, password string) (*models.User, error) {
	// 检查是否开启注册
	var enableRegister string
	err := database.DB.QueryRow("SELECT value FROM options WHERE key = ?", "enable_register").Scan(&enableRegister)
	if err != nil || enableRegister != "true" {
		return nil, fmt.Errorf("注册已关闭")
	}

	// 检查用户名是否已存在
	var existingID int64
	err = database.DB.QueryRow("SELECT id FROM users WHERE username = ? OR email = ?", username, email).Scan(&existingID)
	if err == nil {
		return nil, fmt.Errorf("用户名或邮箱已存在")
	}

	// 密码加密
	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败")
	}

	// 创建用户
	result, err := database.DB.Exec(
		"INSERT INTO users (username, password, email, role, quota, used_quota, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
		username, hashedPassword, email, 0, 100000, 0, 1,
	)
	if err != nil {
		return nil, fmt.Errorf("创建用户失败")
	}

	userID, _ := result.LastInsertId()

	// 查询新创建的用户
	user, err := auth.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户失败")
	}

	return user, nil
}

// Login 用户登录
func Login(username, password string) (*models.User, error) {
	var user models.User
	var hashedPassword string

	// 支持用户名或邮箱登录
	query := "SELECT id, username, email, password, role, quota, used_quota, created_time, status FROM users WHERE (username = ? OR email = ?) AND status = 1"
	row := database.DB.QueryRow(query, username, username)
	err := row.Scan(&user.ID, &user.Username, &user.Email, &hashedPassword, &user.Role, &user.Quota, &user.UsedQuota, &user.CreatedTime, &user.Status)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	// 验证密码
	if !auth.CheckPassword(password, hashedPassword) {
		return nil, fmt.Errorf("密码错误")
	}

	return &user, nil
}

// ListAll 列出所有用户（管理员）
func ListAll() ([]models.User, error) {
	rows, err := database.DB.Query("SELECT id, username, email, role, quota, used_quota, created_time, status FROM users ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.Quota, &user.UsedQuota, &user.CreatedTime, &user.Status)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// GetByID 根据 ID 获取用户
func GetByID(userID string) (*models.User, error) {
	var user models.User
	query := "SELECT id, username, email, role, quota, used_quota, created_time, status FROM users WHERE id = ?"
	row := database.DB.QueryRow(query, userID)
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.Quota, &user.UsedQuota, &user.CreatedTime, &user.Status)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	return &user, nil
}

// Update 更新用户信息（管理员）
func Update(userID string, quota *int64, role *int, status *int) error {
	// 构建动态更新 SQL
	query := "UPDATE users SET "
	var args []interface{}

	if quota != nil {
		query += "quota = ?, "
		args = append(args, *quota)
	}
	if role != nil {
		query += "role = ?, "
		args = append(args, *role)
	}
	if status != nil {
		query += "status = ?, "
		args = append(args, *status)
	}

	// 去掉末尾的逗号和空格
	query = query[:len(query)-2]
	query += " WHERE id = ?"
	args = append(args, userID)

	_, err := database.DB.Exec(query, args...)
	return err
}
