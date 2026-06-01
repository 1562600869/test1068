package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func jsonResponse(w http.ResponseWriter, code int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	json.NewEncoder(w).Encode(Response{Code: code, Message: message, Data: data})
}

func handleOptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

func GetStudents(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query("SELECT id, name, phone, join_date, project, status FROM students ORDER BY id DESC")
	if err != nil {
		jsonResponse(w, 500, "查询失败: "+err.Error(), nil)
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		rows.Scan(&s.ID, &s.Name, &s.Phone, &s.JoinDate, &s.Project, &s.Status)
		students = append(students, s)
	}
	jsonResponse(w, 200, "success", students)
}

func AddStudent(w http.ResponseWriter, r *http.Request) {
	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		jsonResponse(w, 400, "参数错误: "+err.Error(), nil)
		return
	}

	if s.Name == "" || s.Phone == "" {
		jsonResponse(w, 400, "姓名和手机号不能为空", nil)
		return
	}

	if s.JoinDate == "" {
		s.JoinDate = formatDate(time.Now())
	}
	if s.Status == "" {
		s.Status = "在籍"
	}

	result, err := DB.Exec("INSERT INTO students (name, phone, join_date, project, status) VALUES (?, ?, ?, ?, ?)",
		s.Name, s.Phone, s.JoinDate, s.Project, s.Status)
	if err != nil {
		jsonResponse(w, 500, "添加失败: "+err.Error(), nil)
		return
	}

	s.ID, _ = result.LastInsertId()
	jsonResponse(w, 200, "添加成功", s)
}

func UpdateStudent(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/students/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonResponse(w, 400, "无效的ID", nil)
		return
	}

	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		jsonResponse(w, 400, "参数错误: "+err.Error(), nil)
		return
	}

	_, err = DB.Exec("UPDATE students SET name=?, phone=?, join_date=?, project=?, status=? WHERE id=?",
		s.Name, s.Phone, s.JoinDate, s.Project, s.Status, id)
	if err != nil {
		jsonResponse(w, 500, "更新失败: "+err.Error(), nil)
		return
	}

	s.ID = id
	jsonResponse(w, 200, "更新成功", s)
}

func DeleteStudent(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/students/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonResponse(w, 400, "无效的ID", nil)
		return
	}

	_, err = DB.Exec("DELETE FROM checkins WHERE student_id=?", id)
	if err != nil {
		jsonResponse(w, 500, "删除签到记录失败: "+err.Error(), nil)
		return
	}

	_, err = DB.Exec("DELETE FROM purchases WHERE student_id=?", id)
	if err != nil {
		jsonResponse(w, 500, "删除购买记录失败: "+err.Error(), nil)
		return
	}

	_, err = DB.Exec("DELETE FROM students WHERE id=?", id)
	if err != nil {
		jsonResponse(w, 500, "删除失败: "+err.Error(), nil)
		return
	}

	jsonResponse(w, 200, "删除成功", nil)
}

func GetPackages(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query("SELECT id, name, price, valid_days FROM packages ORDER BY id")
	if err != nil {
		jsonResponse(w, 500, "查询失败: "+err.Error(), nil)
		return
	}
	defer rows.Close()

	var packages []Package
	for rows.Next() {
		var p Package
		rows.Scan(&p.ID, &p.Name, &p.Price, &p.ValidDays)
		packages = append(packages, p)
	}
	jsonResponse(w, 200, "success", packages)
}

func AddPackage(w http.ResponseWriter, r *http.Request) {
	var p Package
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		jsonResponse(w, 400, "参数错误: "+err.Error(), nil)
		return
	}

	if p.Name == "" || p.Price <= 0 || p.ValidDays <= 0 {
		jsonResponse(w, 400, "参数不完整", nil)
		return
	}

	result, err := DB.Exec("INSERT INTO packages (name, price, valid_days) VALUES (?, ?, ?)",
		p.Name, p.Price, p.ValidDays)
	if err != nil {
		jsonResponse(w, 500, "添加失败: "+err.Error(), nil)
		return
	}

	p.ID, _ = result.LastInsertId()
	jsonResponse(w, 200, "添加成功", p)
}

func UpdatePackage(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/packages/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonResponse(w, 400, "无效的ID", nil)
		return
	}

	var p Package
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		jsonResponse(w, 400, "参数错误: "+err.Error(), nil)
		return
	}

	_, err = DB.Exec("UPDATE packages SET name=?, price=?, valid_days=? WHERE id=?",
		p.Name, p.Price, p.ValidDays, id)
	if err != nil {
		jsonResponse(w, 500, "更新失败: "+err.Error(), nil)
		return
	}

	p.ID = id
	jsonResponse(w, 200, "更新成功", p)
}

func DeletePackage(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/packages/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonResponse(w, 400, "无效的ID", nil)
		return
	}

	_, err = DB.Exec("DELETE FROM packages WHERE id=?", id)
	if err != nil {
		jsonResponse(w, 500, "删除失败: "+err.Error(), nil)
		return
	}

	jsonResponse(w, 200, "删除成功", nil)
}

func GetPurchases(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query(`
		SELECT p.id, p.student_id, p.package_id, p.purchase_date, p.expire_date,
		       s.name as student_name, pk.name as package_name
		FROM purchases p
		LEFT JOIN students s ON p.student_id = s.id
		LEFT JOIN packages pk ON p.package_id = pk.id
		ORDER BY p.id DESC
	`)
	if err != nil {
		jsonResponse(w, 500, "查询失败: "+err.Error(), nil)
		return
	}
	defer rows.Close()

	var purchases []Purchase
	for rows.Next() {
		var p Purchase
		rows.Scan(&p.ID, &p.StudentID, &p.PackageID, &p.PurchaseDate, &p.ExpireDate,
			&p.StudentName, &p.PackageName)
		purchases = append(purchases, p)
	}
	jsonResponse(w, 200, "success", purchases)
}

func AddPurchase(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID int64 `json:"student_id"`
		PackageID int64 `json:"package_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, 400, "参数错误: "+err.Error(), nil)
		return
	}

	if req.StudentID == 0 || req.PackageID == 0 {
		jsonResponse(w, 400, "学员和套餐不能为空", nil)
		return
	}

	var pkg Package
	err := DB.QueryRow("SELECT id, name, price, valid_days FROM packages WHERE id=?", req.PackageID).
		Scan(&pkg.ID, &pkg.Name, &pkg.Price, &pkg.ValidDays)
	if err != nil {
		jsonResponse(w, 400, "套餐不存在", nil)
		return
	}

	today := formatDate(time.Now())

	var currentExpire string
	err = DB.QueryRow(`
		SELECT expire_date FROM purchases 
		WHERE student_id=? AND purchase_date <= ? AND expire_date >= ?
		ORDER BY expire_date DESC LIMIT 1
	`, req.StudentID, today, today).Scan(&currentExpire)
	if err == nil {
		jsonResponse(w, 400, "该学员已有有效套餐，到期时间为"+currentExpire+"，不能重复购买", nil)
		return
	}

	purchaseDate := time.Now()
	expireDate := purchaseDate.AddDate(0, 0, pkg.ValidDays)

	result, err := DB.Exec(`
		INSERT INTO purchases (student_id, package_id, purchase_date, expire_date)
		VALUES (?, ?, ?, ?)
	`, req.StudentID, req.PackageID, formatDate(purchaseDate), formatDate(expireDate))
	if err != nil {
		jsonResponse(w, 500, "购买失败: "+err.Error(), nil)
		return
	}

	var studentName string
	DB.QueryRow("SELECT name FROM students WHERE id=?", req.StudentID).Scan(&studentName)

	purchase := Purchase{
		ID:           0,
		StudentID:    req.StudentID,
		PackageID:    req.PackageID,
		StudentName:  studentName,
		PackageName:  pkg.Name,
		PurchaseDate: formatDate(purchaseDate),
		ExpireDate:   formatDate(expireDate),
	}
	purchase.ID, _ = result.LastInsertId()

	jsonResponse(w, 200, "购买成功", purchase)
}

func DoCheckIn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID int64 `json:"student_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, 400, "参数错误: "+err.Error(), nil)
		return
	}

	if req.StudentID == 0 {
		jsonResponse(w, 400, "请选择学员", nil)
		return
	}

	today := formatDate(time.Now())

	var validExpire string
	err := DB.QueryRow(`
		SELECT expire_date FROM purchases 
		WHERE student_id=? AND purchase_date <= ? AND expire_date >= ?
		ORDER BY expire_date DESC LIMIT 1
	`, req.StudentID, today, today).Scan(&validExpire)
	if err != nil {
		jsonResponse(w, 400, "该学员没有有效套餐，无法签到", nil)
		return
	}

	var existing int
	DB.QueryRow("SELECT COUNT(*) FROM checkins WHERE student_id=? AND check_date=?", req.StudentID, today).Scan(&existing)
	if existing > 0 {
		jsonResponse(w, 400, "该学员今日已签到", nil)
		return
	}

	result, err := DB.Exec("INSERT INTO checkins (student_id, check_date) VALUES (?, ?)", req.StudentID, today)
	if err != nil {
		jsonResponse(w, 500, "签到失败: "+err.Error(), nil)
		return
	}

	var studentName string
	DB.QueryRow("SELECT name FROM students WHERE id=?", req.StudentID).Scan(&studentName)

	checkIn := CheckIn{
		ID:          0,
		StudentID:   req.StudentID,
		StudentName: studentName,
		CheckDate:   today,
	}
	checkIn.ID, _ = result.LastInsertId()

	jsonResponse(w, 200, "签到成功", checkIn)
}

func GetCheckInRank(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	firstDay := formatDate(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local))
	today := formatDate(now)

	rows, err := DB.Query(`
		SELECT c.student_id, s.name as student_name, COUNT(*) as count
		FROM checkins c
		LEFT JOIN students s ON c.student_id = s.id
		WHERE c.check_date >= ? AND c.check_date <= ?
		GROUP BY c.student_id
		ORDER BY count DESC
		LIMIT 10
	`, firstDay, today)
	if err != nil {
		jsonResponse(w, 500, "查询失败: "+err.Error(), nil)
		return
	}
	defer rows.Close()

	var rank []CheckInRank
	for rows.Next() {
		var r CheckInRank
		rows.Scan(&r.StudentID, &r.StudentName, &r.Count)
		rank = append(rank, r)
	}

	for i := range rank {
		rank[i].Count = rank[i].Count
	}

	jsonResponse(w, 200, "success", rank)
}

func GetExpireWarnings(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	warningDate := todayDate.AddDate(0, 0, 7)

	rows, err := DB.Query(`
		SELECT p.student_id, s.name as student_name, pk.name as package_name, p.expire_date
		FROM purchases p
		LEFT JOIN students s ON p.student_id = s.id
		LEFT JOIN packages pk ON p.package_id = pk.id
		WHERE p.expire_date >= ? AND p.expire_date <= ?
		ORDER BY p.expire_date ASC
	`, formatDate(todayDate), formatDate(warningDate))
	if err != nil {
		jsonResponse(w, 500, "查询失败: "+err.Error(), nil)
		return
	}
	defer rows.Close()

	var warnings []ExpireWarning
	for rows.Next() {
		var w ExpireWarning
		var expireDateStr string
		rows.Scan(&w.StudentID, &w.StudentName, &w.PackageName, &expireDateStr)

		expireDate, _ := parseDate(expireDateStr)
		daysLeft := int(expireDate.Sub(todayDate).Hours() / 24)
		if daysLeft < 0 {
			daysLeft = 0
		}

		w.ExpireDate = expireDateStr
		w.DaysLeft = daysLeft
		warnings = append(warnings, w)
	}

	jsonResponse(w, 200, "success", warnings)
}

func GetCheckIns(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	date := r.URL.Query().Get("date")

	query := `
		SELECT c.id, c.student_id, c.check_date, s.name as student_name
		FROM checkins c
		LEFT JOIN students s ON c.student_id = s.id
		WHERE 1=1
	`
	args := []interface{}{}

	if studentID != "" {
		query += " AND c.student_id = ?"
		id, _ := strconv.ParseInt(studentID, 10, 64)
		args = append(args, id)
	}
	if date != "" {
		query += " AND c.check_date = ?"
		args = append(args, date)
	}

	query += " ORDER BY c.id DESC LIMIT 100"

	var rows *sql.Rows
	var err error
	if len(args) > 0 {
		rows, err = DB.Query(query, args...)
	} else {
		rows, err = DB.Query(query)
	}
	if err != nil {
		jsonResponse(w, 500, "查询失败: "+err.Error(), nil)
		return
	}
	defer rows.Close()

	var checkIns []CheckIn
	for rows.Next() {
		var c CheckIn
		rows.Scan(&c.ID, &c.StudentID, &c.CheckDate, &c.StudentName)
		checkIns = append(checkIns, c)
	}
	jsonResponse(w, 200, "success", checkIns)
}
