package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// --- 雙資料庫變數 ---
var userDB *sql.DB
var projectDB *sql.DB

// --- 資料庫模型 (Structs) ---
// (Task, Project, ProjectTool, Requirement, User 保持不變)
type Task struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Start        string `json:"start"`
	DurationDays int    `json:"durationDays"`
	Priority     int    `json:"priority"`
	Color        string `json:"color"`
	Owner        string `json:"owner"`
	Points       int    `json:"points"`
}
type Project struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Subsystem     string `json:"subsystem"`
	Team          string `json:"team"`
	OwnerUsername string `json:"owner_username"`
}
type ProjectTool struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	ToolName  string `json:"tool_name"`
	ToolType  string `json:"tool_type"`
}
type Requirement struct {
	ID         string `json:"id"`
	ToolID     string `json:"tool_id"`
	ReqIDStr   string `json:"req_id_str"`
	ReqLevel   string `json:"req_level"`
	ReqContent string `json:"req_content"`
	ReqNotes   string `json:"req_notes"`
}
// *** MoneyItem (已修改) ***
type MoneyItem struct {
	ID           string  `json:"id"`
	ToolID       string  `json:"tool_id"`
	ItemName     string  `json:"item_name"`
	ItemPurpose  string  `json:"item_purpose"`
	ItemPrice    float64 `json:"item_price"`
	ItemQuantity int     `json:"item_quantity"`
	PayFor       string  `json:"pay_for"`       // *** 新增 ***
	IsReimbursed bool    `json:"is_reimbursed"` // *** 新增 ***
}
type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	Team        string `json:"team"`
	Role        string `json:"role"`
	TotalPoints int    `json:"total_points"`
	Password    string `json:"-"`
}

// --- 請求綁定 (Request Structs) ---
// (LoginRequest, CreateProjectRequest, CreateToolRequest, CreateRequirementRequest, CreatePrefixRequest, CreateLevelRequest, CreateUserRequest, AdjustPointsRequest 保持不變)
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type CreateProjectRequest struct {
	Name      string `json:"name" binding:"required"`
	Subsystem string `json:"subsystem" binding:"required"`
	Team      string `json:"team" binding:"required"`
}
type CreateToolRequest struct {
	ToolName string `json:"tool_name" binding:"required"`
	ToolType string `json:"tool_type" binding:"required"`
}
type CreateRequirementRequest struct {
	ReqIDStr   string `json:"req_id_str" binding:"required"`
	ReqLevel   string `json:"req_level"`
	ReqContent string `json:"req_content"`
	ReqNotes   string `json:"req_notes"`
}
type CreatePrefixRequest struct {
	PrefixName string `json:"prefix_name" binding:"required"`
}
type CreateLevelRequest struct {
	LevelName string `json:"level_name" binding:"required"`
}
// *** CreateMoneyItemRequest (已修改) ***
type CreateMoneyItemRequest struct {
	ItemName     string  `json:"item_name" binding:"required"`
	ItemPurpose  string  `json:"item_purpose"`
	ItemPrice    float64 `json:"item_price"`
	ItemQuantity int     `json:"item_quantity" binding:"min=1"`
	PayFor       string  `json:"pay_for"`       // *** 新增 ***
	IsReimbursed bool    `json:"is_reimbursed"` // *** 新增 ***
}
// *** UpdateMoneyItemRequest (*** 新增 ***) ***
type UpdateMoneyItemRequest struct {
	IsReimbursed bool `json:"is_reimbursed"`
}
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name"`
	Team     string `json:"team"`
	Role     string `json:"role" binding:"required"`
}
type AdjustPointsRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Amount int    `json:"amount"`
	Reason string `json:"reason" binding:"required"`
}
type PointsLogEntry struct {
	Timestamp         time.Time `json:"timestamp"`
	AdjusterUsername  string    `json:"adjuster_username"`
	RecipientName     string    `json:"recipient_name"`
	RecipientUsername string    `json:"recipient_username"`
	Amount            int       `json:"amount"`
	Reason            string    `json:"reason"`
}

// --- ID 轉換輔助函數 (保持不變) ---
func parseID(idStr string) (int64, error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return id, nil
}
func formatID(id int64) string { return strconv.FormatInt(id, 10) }

// --- 主要進入點 ---
func main() {
	initUserDB()
	initProjectDB()
	router := gin.Default()
	router.GET("/", func(c *gin.Context) { c.File("./login.html") })
	router.GET("/projects", func(c *gin.Context) { c.File("./projects.html") })
	router.GET("/gantt", func(c *gin.Context) { c.File("./gantt.html") })
	router.GET("/admin", func(c *gin.Context) { c.File("./admin.html") })
	router.GET("/project-dashboard", func(c *gin.Context) { c.File("./project_dashboard.html") })
	router.GET("/requirement", func(c *gin.Context) { c.File("./requirement.html") })
	router.GET("/money", func(c *gin.Context) { c.File("./money.html") })
	router.GET("/leaderboard", func(c *gin.Context) { c.File("./leaderboard.html") })
	router.GET("/team-management", func(c *gin.Context) { c.File("./team_management.html") })
	router.GET("/points-log", func(c *gin.Context) { c.File("./points_log.html") })

	router.GET("/login.html", func(c *gin.Context) { c.File("./login.html") })
	router.GET("/projects.html", func(c *gin.Context) { c.File("./projects.html") })
	router.GET("/gantt.html", func(c *gin.Context) { c.File("./gantt.html") })
	router.GET("/admin.html", func(c *gin.Context) { c.File("./admin.html") })
	router.GET("/project_dashboard.html", func(c *gin.Context) { c.File("./project_dashboard.html") })
	router.GET("/requirement.html", func(c *gin.Context) { c.File("./requirement.html") })
	router.GET("/money.html", func(c *gin.Context) { c.File("./money.html") })
	router.GET("/leaderboard.html", func(c *gin.Context) { c.File("./leaderboard.html") })
	router.GET("/team_management.html", func(c *gin.Context) { c.File("./team_management.html") })
	router.GET("/points_log.html", func(c *gin.Context) { c.File("./points_log.html") })

	api := router.Group("/api")
	{
		api.POST("/auth/login", handleLogin)
		projects := api.Group("/projects")
		projects.Use(authMiddleware())
		{
			projects.GET("", handleGetProjects)
			projects.POST("", handleCreateProject)
			privateProjects := projects.Group("/:project_id")
			privateProjects.Use(projectAuthMiddleware)
			{
				privateProjects.GET("", handleGetProjectByID)
				privateProjects.DELETE("", handleDeleteProject)
				privateProjects.GET("/tools", handleGetTools)
				privateProjects.POST("/tools", handleCreateTool)
			}
		}
		tools := api.Group("/tools")
		tools.Use(authMiddleware())
		{
			privateTools := tools.Group("/:tool_id")
			{
				privateTools.DELETE("", handleDeleteTool)
				privateTools.GET("/tasks", handleGetTasks)
				privateTools.POST("/tasks", handleSaveTasks)
				privateTools.GET("/requirements", handleGetRequirements)
				privateTools.POST("/requirements", handleCreateRequirement)
				privateTools.GET("/money-items", handleGetMoneyItems)
				privateTools.POST("/money-items", handleCreateMoneyItem)
			}
		}
		reqs := api.Group("/requirements")
		reqs.Use(authMiddleware())
		{
			reqs.DELETE("/:req_id", handleDeleteRequirement)
		}
		moneyItems := api.Group("/money-items")
		moneyItems.Use(authMiddleware())
		{
			moneyItems.DELETE("/:item_id", handleDeleteMoneyItem)
			moneyItems.PUT("/:item_id", handleUpdateMoneyItem) // *** 新增 ***
		}
		reqSettings := api.Group("/requirements-settings")
		reqSettings.Use(authMiddleware())
		{
			reqSettings.GET("/prefixes", handleGetPrefixes)
			reqSettings.POST("/prefixes", handleCreatePrefix)
			reqSettings.GET("/levels", handleGetLevels)
			reqSettings.POST("/levels", handleCreateLevel)
		}
		admin := api.Group("/admin")
		admin.Use(authMiddleware())
		admin.Use(adminAuthMiddleware())
		{
			admin.GET("/users", handleGetUsers)
			admin.POST("/users", handleCreateUser)
			admin.DELETE("/users/:id", handleDeleteUser)
			admin.POST("/clear-all-data", handleClearAllData)
		}

		team := api.Group("/team")
		team.Use(authMiddleware())
		team.Use(teamManagerAuthMiddleware())
		{
			team.GET("/users", handleGetTeamUsers)
			team.POST("/points/adjust", handleAdjustPoints)
		}
		points := api.Group("/points")
		points.Use(authMiddleware())
		{
			points.GET("/leaderboard", handleGetLeaderboard)
			points.GET("/log", handleGetPointsLog)
		}
	}
	log.Println("伺服器啟動於 http://localhost:8080")
	log.Println("【重要】資料庫連線字串請透過環境變數 USER_DB_URL 和 PROJECT_DB_URL 設定。")
	router.Run(":8080")
}

// --- 資料庫初始化 (保持不變) ---
func connectDB(envVar string) *sql.DB {
	connStr := os.Getenv(envVar)
	if connStr == "" {
		log.Fatalf("FATAL: 環境變數 %s 未設定。", envVar)
	}
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("無法連線到 CockroachDB (%s): %v", envVar, err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("無法 Ping CockroachDB (%s): %v", envVar, err)
	}
	log.Printf("成功連線到 CockroachDB: %s", envVar)
	return db
}
func initUserDB() {
	userDB = connectDB("USER_DB_URL")
	createPointsLogTable := `
	CREATE TABLE IF NOT EXISTS points_log (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL,
		adjuster_username VARCHAR(100) NOT NULL,
		amount INT NOT NULL,
		reason VARCHAR(255),
		timestamp TIMESTAMPTZ NOT NULL DEFAULT now()
	);`
	if _, err := userDB.Exec(createPointsLogTable); err != nil {
		log.Fatalf("無法建立 points_log 表: %v", err)
	}
	log.Println("points_log 表已確認存在。")
}
func initProjectDB() {
	projectDB = connectDB("PROJECT_DB_URL")
	// *** 注意 ***：您需要手動為 'money_items' 表添加 'pay_for' 和 'is_reimbursed' 欄位
	// 例如:
	// ALTER TABLE money_items ADD COLUMN IF NOT EXISTS pay_for VARCHAR(100) DEFAULT '';
	// ALTER TABLE money_items ADD COLUMN IF NOT EXISTS is_reimbursed BOOLEAN DEFAULT false;
}

// --- 專案 API Handlers ---
// (handleLogin, handleGetProjects, handleGetProjectByID, handleCreateProject, handleDeleteProject 保持不變)
func handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求"})
		return
	}
	var user User
	var internalID int64
	err := userDB.QueryRow("SELECT id, username, name, team, role, total_points, password FROM users WHERE username = $1", req.Username).Scan(&internalID, &user.Username, &user.Name, &user.Team, &user.Role, &user.TotalPoints, &user.Password)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "使用者名稱或密碼錯誤"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "資料庫錯誤: " + err.Error()})
		return
	}
	if user.Password != req.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "使用者名稱或密碼錯誤"})
		return
	}
	user.ID = formatID(internalID)
	user.Password = ""
	c.JSON(http.StatusOK, gin.H{"token": user.Username, "user": user})
}
func handleGetProjects(c *gin.Context) {
	role, _ := c.Get("role")
	roleStr := role.(string)
	currentUserTeam, _ := c.Get("team")
	currentUserTeamStr := currentUserTeam.(string)
	var rows *sql.Rows
	var err error
	if roleStr == "Admin" {
		rows, err = projectDB.Query("SELECT id, name, subsystem, team, owner_username FROM projects")
	} else {
		query := "SELECT id, name, subsystem, team, owner_username FROM projects WHERE team = $1"
		rows, err = projectDB.Query(query, currentUserTeamStr)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢專案"})
		return
	}
	defer rows.Close()
	projects := []Project{}
	for rows.Next() {
		var p Project
		var internalID int64
		if err := rows.Scan(&internalID, &p.Name, &p.Subsystem, &p.Team, &p.OwnerUsername); err != nil {
			continue
		}
		p.ID = formatID(internalID)
		projects = append(projects, p)
	}
	c.JSON(http.StatusOK, projects)
}
func handleGetProjectByID(c *gin.Context) {
	project := c.MustGet("project").(Project)
	c.JSON(http.StatusOK, project)
}
func handleCreateProject(c *gin.Context) {
	ownerUsername, _ := c.Get("username")
	ownerStr := ownerUsername.(string)
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	var newInternalID int64
	query := "INSERT INTO projects (name, subsystem, team, owner_username) VALUES ($1, $2, $3, $4) RETURNING id"
	err := projectDB.QueryRow(query, req.Name, req.Subsystem, req.Team, ownerStr).Scan(&newInternalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "專案創建失敗: " + err.Error()})
		return
	}
	newProject := Project{ID: formatID(newInternalID), Name: req.Name, Subsystem: req.Subsystem, Team: req.Team, OwnerUsername: ownerStr}
	c.JSON(http.StatusCreated, newProject)
}
func handleDeleteProject(c *gin.Context) {
	project := c.MustGet("project").(Project)
	internalPID, _ := parseID(project.ID)
	_, err := projectDB.Exec("DELETE FROM projects WHERE id = $1", internalPID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除專案失敗: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- 工具 (Tools) API Handlers (保持不變) ---
// (handleGetTools, handleCreateTool, handleDeleteTool)
func handleGetTools(c *gin.Context) {
	project := c.MustGet("project").(Project)
	internalPID, _ := parseID(project.ID)
	rows, err := projectDB.Query("SELECT id, tool_name, tool_type FROM project_tools WHERE project_id = $1", internalPID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢工具"})
		return
	}
	defer rows.Close()
	tools := []ProjectTool{}
	for rows.Next() {
		var t ProjectTool
		var internalID int64
		if err := rows.Scan(&internalID, &t.ToolName, &t.ToolType); err != nil {
			continue
		}
		t.ID = formatID(internalID)
		t.ProjectID = project.ID
		tools = append(tools, t)
	}
	c.JSON(http.StatusOK, tools)
}
func handleCreateTool(c *gin.Context) {
	project := c.MustGet("project").(Project)
	internalPID, _ := parseID(project.ID)
	var req CreateToolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	var newInternalID int64
	query := "INSERT INTO project_tools (project_id, tool_name, tool_type) VALUES ($1, $2, $3) RETURNING id"
	err := projectDB.QueryRow(query, internalPID, req.ToolName, req.ToolType).Scan(&newInternalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "建立工具失敗: " + err.Error()})
		return
	}
	newTool := ProjectTool{ID: formatID(newInternalID), ProjectID: project.ID, ToolName: req.ToolName, ToolType: req.ToolType}
	c.JSON(http.StatusCreated, newTool)
}
func handleDeleteTool(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	result, err := projectDB.Exec("DELETE FROM project_tools WHERE id = $1", internalTID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除工具失敗: " + err.Error()})
		return
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到該工具"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- 任務 (Tasks) API Handlers ---
// (handleGetTasks, handleSaveTasks 保持不變)
func handleGetTasks(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	rows, err := projectDB.Query("SELECT id, name, start, durationdays, priority, color, owner, points FROM tasks_gantt WHERE tool_id = $1 ORDER BY id ASC", internalTID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢 Gantt 任務"})
		return
	}
	defer rows.Close()
	tasks := []Task{}
	for rows.Next() {
		var t Task
		var internalID int64
		if err := rows.Scan(&internalID, &t.Name, &t.Start, &t.DurationDays, &t.Priority, &t.Color, &t.Owner, &t.Points); err != nil {
			continue
		}
		t.ID = formatID(internalID)
		tasks = append(tasks, t)
	}
	c.JSON(http.StatusOK, tasks)
}
func handleSaveTasks(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	var tasks []Task
	if err := c.ShouldBindJSON(&tasks); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的 Gantt 任務資料格式"})
		return
	}
	role, _ := c.Get("role")
	roleStr := role.(string)
	tx, err := projectDB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法啟動交易"})
		return
	}
	if roleStr == "User" {
		currentPoints := make(map[string]int)
		rows, err := tx.Query("SELECT id, points FROM tasks_gantt WHERE tool_id = $1", internalTID)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "權限檢查失敗：無法讀取現有積分"})
			return
		}
		for rows.Next() {
			var internalID int64
			var points int
			if err := rows.Scan(&internalID, &points); err == nil {
				currentPoints[formatID(internalID)] = points
			}
		}
		rows.Close()
		for i, task := range tasks {
			if p, exists := currentPoints[task.ID]; exists {
				tasks[i].Points = p
			} else {
				tasks[i].Points = 0
			}
		}
	}
	_, err = tx.Exec("DELETE FROM tasks_gantt WHERE tool_id = $1", internalTID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除舊任務失敗"})
		return
	}
	stmt, err := tx.Prepare("INSERT INTO tasks_gantt (name, start, durationdays, priority, color, owner, points, tool_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)")
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "準備插入任務失敗"})
		return
	}
	defer stmt.Close()
	for _, task := range tasks {
		_, err = stmt.Exec(task.Name, task.Start, task.DurationDays, task.Priority, task.Color, task.Owner, task.Points, internalTID)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "插入任務時失敗: " + err.Error()})
			return
		}
	}
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交交易失敗"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "Gantt 任務儲存成功"})
}

// --- 需求 (Requirements) API Handlers (保持不變) ---
// (handleGetRequirements, handleCreateRequirement, handleDeleteRequirement)
func handleGetRequirements(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	rows, err := projectDB.Query("SELECT id, req_id_str, req_level, req_content, req_notes FROM requirements WHERE tool_id = $1 ORDER BY id ASC", internalTID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢需求"})
		return
	}
	defer rows.Close()
	requirements := []Requirement{}
	for rows.Next() {
		var r Requirement
		var internalID int64
		if err := rows.Scan(&internalID, &r.ReqIDStr, &r.ReqLevel, &r.ReqContent, &r.ReqNotes); err != nil {
			continue
		}
		r.ID = formatID(internalID)
		r.ToolID = toolIDStr
		requirements = append(requirements, r)
	}
	c.JSON(http.StatusOK, requirements)
}
func handleCreateRequirement(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	var req CreateRequirementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	var newInternalID int64
	query := "INSERT INTO requirements (tool_id, req_id_str, req_level, req_content, req_notes) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	err = projectDB.QueryRow(query, internalTID, req.ReqIDStr, req.ReqLevel, req.ReqContent, req.ReqNotes).Scan(&newInternalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "建立需求失敗: " + err.Error()})
		return
	}
	newReq := Requirement{ID: formatID(newInternalID), ToolID: toolIDStr, ReqIDStr: req.ReqIDStr, ReqLevel: req.ReqLevel, ReqContent: req.ReqContent, ReqNotes: req.ReqNotes}
	c.JSON(http.StatusCreated, newReq)
}
func handleDeleteRequirement(c *gin.Context) {
	reqIDStr := c.Param("req_id")
	internalRID, err := parseID(reqIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的需求 ID"})
		return
	}
	result, err := projectDB.Exec("DELETE FROM requirements WHERE id = $1", internalRID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除需求失敗: " + err.Error()})
		return
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到該需求"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- 需求設定 (Req Settings) API Handlers (保持不變) ---
// (handleGetPrefixes, handleCreatePrefix, handleGetLevels, handleCreateLevel)
func handleGetPrefixes(c *gin.Context) {
	rows, err := projectDB.Query("SELECT prefix_name FROM global_req_prefixes ORDER BY id")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢前綴"})
		return
	}
	defer rows.Close()
	prefixes := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			continue
		}
		prefixes = append(prefixes, p)
	}
	c.JSON(http.StatusOK, prefixes)
}
func handleCreatePrefix(c *gin.Context) {
	var req CreatePrefixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	prefixName := strings.ToUpper(strings.TrimSpace(req.PrefixName))
	if prefixName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "前綴名稱不可為空"})
		return
	}
	_, err := projectDB.Exec("INSERT INTO global_req_prefixes (prefix_name) VALUES ($1) ON CONFLICT (prefix_name) DO NOTHING", prefixName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "建立前綴失敗: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"prefix_name": prefixName})
}
func handleGetLevels(c *gin.Context) {
	rows, err := projectDB.Query("SELECT level_name FROM global_req_levels ORDER BY id")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢層面"})
		return
	}
	defer rows.Close()
	levels := []string{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			continue
		}
		levels = append(levels, l)
	}
	c.JSON(http.StatusOK, levels)
}
func handleCreateLevel(c *gin.Context) {
	var req CreateLevelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	levelName := strings.TrimSpace(req.LevelName)
	if levelName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "層面名稱不可為空"})
		return
	}
	_, err := projectDB.Exec("INSERT INTO global_req_levels (level_name) VALUES ($1) ON CONFLICT (level_name) DO NOTHING", levelName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "建立層面失敗: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"level_name": levelName})
}

// --- 收支 (Money) API Handlers ---
// *** handleGetMoneyItems (已修改) ***
func handleGetMoneyItems(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	// *** 修改：SELECT 查詢增加了 pay_for 和 is_reimbursed ***
	rows, err := projectDB.Query("SELECT id, item_name, item_purpose, item_price, item_quantity, pay_for, is_reimbursed FROM money_items WHERE tool_id = $1 ORDER BY id ASC", internalTID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢收支項目"})
		return
	}
	defer rows.Close()
	items := []MoneyItem{}
	for rows.Next() {
		var i MoneyItem
		var internalID int64
		// *** 修改：Scan 增加了 &i.PayFor 和 &i.IsReimbursed ***
		if err := rows.Scan(&internalID, &i.ItemName, &i.ItemPurpose, &i.ItemPrice, &i.ItemQuantity, &i.PayFor, &i.IsReimbursed); err != nil {
			log.Printf("掃描 money_items 失敗: %v", err) // 添加日誌
			continue
		}
		i.ID = formatID(internalID)
		i.ToolID = toolIDStr
		items = append(items, i)
	}
	c.JSON(http.StatusOK, items)
}

// *** handleCreateMoneyItem (已修改) ***
func handleCreateMoneyItem(c *gin.Context) {
	toolIDStr := c.Param("tool_id")
	internalTID, err := parseID(toolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的工具 ID"})
		return
	}
	var req CreateMoneyItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	var newInternalID int64
	// *** 修改：INSERT 查詢增加了 pay_for 和 is_reimbursed ***
	query := "INSERT INTO money_items (tool_id, item_name, item_purpose, item_price, item_quantity, pay_for, is_reimbursed) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id"
	// *** 修改：QueryRow 增加了 req.PayFor 和 req.IsReimbursed ***
	err = projectDB.QueryRow(query, internalTID, req.ItemName, req.ItemPurpose, req.ItemPrice, req.ItemQuantity, req.PayFor, req.IsReimbursed).Scan(&newInternalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "建立項目失敗: " + err.Error()})
		return
	}
	// *** 修改：回傳的 newItem 結構增加了新欄位 ***
	newItem := MoneyItem{
		ID:           formatID(newInternalID),
		ToolID:       toolIDStr,
		ItemName:     req.ItemName,
		ItemPurpose:  req.ItemPurpose,
		ItemPrice:    req.ItemPrice,
		ItemQuantity: req.ItemQuantity,
		PayFor:       req.PayFor,
		IsReimbursed: req.IsReimbursed,
	}
	c.JSON(http.StatusCreated, newItem)
}

// (handleDeleteMoneyItem 保持不變)
func handleDeleteMoneyItem(c *gin.Context) {
	itemIDStr := c.Param("item_id")
	internalRID, err := parseID(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的項目 ID"})
		return
	}
	result, err := projectDB.Exec("DELETE FROM money_items WHERE id = $1", internalRID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除項目失敗: " + err.Error()})
		return
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到該項目"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// *** handleUpdateMoneyItem (*** 新增 ***) ***
// 此 handler 用於更新還款狀態
func handleUpdateMoneyItem(c *gin.Context) {
	itemIDStr := c.Param("item_id")
	internalID, err := parseID(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的項目 ID 格式"})
		return
	}

	var req UpdateMoneyItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}

	_, err = projectDB.Exec("UPDATE money_items SET is_reimbursed = $1 WHERE id = $2", req.IsReimbursed, internalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新還款狀態失敗: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- 管理員 API Handlers (保持不變) ---
// (handleClearAllData, handleGetUsers, handleCreateUser, handleDeleteUser)
func handleClearAllData(c *gin.Context) {
	_, err := projectDB.Exec("TRUNCATE projects RESTART IDENTITY CASCADE")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除 projects 失敗: " + err.Error()})
		return
	}
	_, err = projectDB.Exec("TRUNCATE project_tools RESTART IDENTITY CASCADE")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除 project_tools 失敗: " + err.Error()})
		return
	}
	_, err = projectDB.Exec("TRUNCATE tasks_gantt RESTART IDENTITY")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除 tasks_gantt 失敗: " + err.Error()})
		return
	}
	_, err = projectDB.Exec("TRUNCATE requirements RESTART IDENTITY")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除 requirements 失敗: " + err.Error()})
		return
	}
	_, err = projectDB.Exec("TRUNCATE money_items RESTART IDENTITY")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除 money_items 失敗: " + err.Error()})
		return
	}
	_, err = userDB.Exec("DELETE FROM users WHERE id != 1")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除 users 失敗"})
		return
	}
	_, err = userDB.Exec("UPDATE users SET role = 'Admin', total_points = 0 WHERE id = 1")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重設 admin 帳號失敗"})
		return
	}
	_, err = userDB.Exec("TRUNCATE points_log")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清空 points_log 失敗"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "所有資料已清除，管理員帳號 'admin' (ID 1) 已保留。"})
}
func handleGetUsers(c *gin.Context) {
	rows, err := userDB.Query("SELECT id, username, name, team, role, total_points FROM users")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢使用者"})
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		var internalID int64
		if err := rows.Scan(&internalID, &u.Username, &u.Name, &u.Team, &u.Role, &u.TotalPoints); err != nil {
			continue
		}
		u.ID = formatID(internalID)
		users = append(users, u)
	}
	c.JSON(http.StatusOK, users)
}
func handleCreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	if req.Role != "User" && req.Role != "TeamManager" && req.Role != "Admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的角色 (Role)"})
		return
	}
	var newInternalID int64
	query := "INSERT INTO users (username, password, name, team, role, total_points) VALUES ($1, $2, $3, $4, $5, 0) RETURNING id"
	err := userDB.QueryRow(query, req.Username, req.Password, req.Name, req.Team, req.Role).Scan(&newInternalID)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			c.JSON(http.StatusConflict, gin.H{"error": "此使用者名稱已被註冊"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "資料庫執行失敗: " + err.Error()})
		return
	}
	newUser := User{ID: formatID(newInternalID), Username: req.Username, Name: req.Name, Team: req.Team, Role: req.Role, TotalPoints: 0}
	c.JSON(http.StatusCreated, newUser)
}
func handleDeleteUser(c *gin.Context) {
	userIDStr := c.Param("id")
	if userIDStr == "1" {
		c.JSON(http.StatusForbidden, gin.H{"error": "無法刪除主要的管理員帳號 (ID 1)"})
		return
	}
	internalID, err := parseID(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的使用者 ID 格式"})
		return
	}
	result, err := userDB.Exec("DELETE FROM users WHERE id = $1", internalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除使用者失敗: " + err.Error()})
		return
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到該使用者"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- 積分/團隊 API Handlers ---
// (handleGetLeaderboard, handleGetTeamUsers, handleAdjustPoints, handleGetPointsLog 保持不變)
func handleGetLeaderboard(c *gin.Context) {
	currentUserTeam, _ := c.Get("team")
	currentUserTeamStr := currentUserTeam.(string)
	rows, err := userDB.Query("SELECT id, username, name, team, role, total_points FROM users WHERE team = $1 ORDER BY total_points DESC", currentUserTeamStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢排行榜"})
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		var internalID int64
		if err := rows.Scan(&internalID, &u.Username, &u.Name, &u.Team, &u.Role, &u.TotalPoints); err != nil {
			continue
		}
		u.ID = formatID(internalID)
		users = append(users, u)
	}
	c.JSON(http.StatusOK, users)
}
func handleGetTeamUsers(c *gin.Context) {
	currentUserTeam, _ := c.Get("team")
	currentUserTeamStr := currentUserTeam.(string)
	rows, err := userDB.Query("SELECT id, username, name, team, role, total_points FROM users WHERE team = $1", currentUserTeamStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢團隊成員"})
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		var internalID int64
		if err := rows.Scan(&internalID, &u.Username, &u.Name, &u.Team, &u.Role, &u.TotalPoints); err != nil {
			continue
		}
		u.ID = formatID(internalID)
		users = append(users, u)
	}
	c.JSON(http.StatusOK, users)
}
func handleAdjustPoints(c *gin.Context) {
	var req AdjustPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求: " + err.Error()})
		return
	}
	adjusterUsername, _ := c.Get("username")
	adjusterUsernameStr := adjusterUsername.(string)
	adjusterRole, _ := c.Get("role")
	adjusterRoleStr := adjusterRole.(string)
	adjusterTeam, _ := c.Get("team")
	adjusterTeamStr := adjusterTeam.(string)
	targetUserID, err := parseID(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的使用者 ID 格式"})
		return
	}
	tx, err := userDB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法啟動資料庫交易"})
		return
	}
	var targetUserTeam string
	err = tx.QueryRow("SELECT team FROM users WHERE id = $1 FOR UPDATE", targetUserID).Scan(&targetUserTeam)
	if err == sql.ErrNoRows {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到目標使用者"})
		return
	}
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查詢使用者失敗: " + err.Error()})
		return
	}
	if adjusterRoleStr != "Admin" && targetUserTeam != adjusterTeamStr {
		tx.Rollback()
		c.JSON(http.StatusForbidden, gin.H{"error": "權限不足：您只能管理您自己團隊的成員"})
		return
	}
	_, err = tx.Exec("UPDATE users SET total_points = total_points + $1 WHERE id = $2", req.Amount, targetUserID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新積分失敗: " + err.Error()})
		return
	}
	_, err = tx.Exec("INSERT INTO points_log (user_id, adjuster_username, amount, reason, timestamp) VALUES ($1, $2, $3, $4, $5)", targetUserID, adjusterUsernameStr, req.Amount, req.Reason, time.Now())
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "寫入積分日誌失敗: " + err.Error()})
		return
	}
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交交易失敗"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "reason": req.Reason, "amount": req.Amount})
}
func handleGetPointsLog(c *gin.Context) {
	query := `
		SELECT l.timestamp, l.adjuster_username, u.name, u.username, l.amount, l.reason 
		FROM points_log l
		JOIN users u ON l.user_id = u.id
		ORDER BY l.timestamp DESC
		LIMIT 100`
	rows, err := userDB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法查詢積分日誌"})
		return
	}
	defer rows.Close()
	logs := []PointsLogEntry{}
	for rows.Next() {
		var entry PointsLogEntry
		if err := rows.Scan(&entry.Timestamp, &entry.AdjusterUsername, &entry.RecipientName, &entry.RecipientUsername, &entry.Amount, &entry.Reason); err != nil {
			log.Printf("掃描 points_log 失敗: %v", err)
			continue
		}
		logs = append(logs, entry)
	}
	c.JSON(http.StatusOK, logs)
}

// --- 認證中間件 (Middleware) ---
// (authMiddleware, adminAuthMiddleware, teamManagerAuthMiddleware, projectAuthMiddleware 保持不變)
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未提供 Token"})
			return
		}
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token 格式錯誤"})
			return
		}
		token := tokenParts[1]
		var role string
		var team string
		err := userDB.QueryRow("SELECT role, team FROM users WHERE username = $1", token).Scan(&role, &team)
		if err == sql.ErrNoRows {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token 無效 (使用者不存在)"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "資料庫查詢 Token 失敗"})
			return
		}
		c.Set("username", token)
		c.Set("role", role)
		c.Set("team", team)
		c.Next()
	}
}
func adminAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "認證狀態遺失"})
			return
		}
		if role.(string) != "Admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "權限不足 (需要管理員權限)"})
			return
		}
		c.Next()
	}
}
func teamManagerAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "認證狀態遺失"})
			return
		}
		roleStr := role.(string)
		if roleStr != "TeamManager" && roleStr != "Admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "權限不足 (需要團隊管理員或更高權限)"})
			return
		}
		c.Next()
	}
}
func projectAuthMiddleware(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	role, _ := c.Get("role")
	roleStr := role.(string)
	currentUserTeam, _ := c.Get("team")
	currentUserTeamStr := currentUserTeam.(string)
	internalPID, err := parseID(projectIDStr)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "無效的專案 ID 格式"})
		return
	}
	var project Project
	var internalID int64
	err = projectDB.QueryRow("SELECT id, name, subsystem, team, owner_username FROM projects WHERE id = $1", internalPID).Scan(&internalID, &project.Name, &project.Subsystem, &project.Team, &project.OwnerUsername)
	if err == sql.ErrNoRows {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "找不到指定的專案"})
		return
	}
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "資料庫查詢錯誤"})
		return
	}
	project.ID = formatID(internalID)
	if roleStr == "Admin" {
	} else if project.Team == currentUserTeamStr {
	} else {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "權限不足：您不屬於此專案的團隊"})
		return
	}
	c.Set("project", project)
	c.Next()
}