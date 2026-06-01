package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

type Student struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	JoinDate    string `json:"join_date"`
	Project     string `json:"project"`
	Status      string `json:"status"`
}

type Package struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Price       int64  `json:"price"`
	ValidDays   int    `json:"valid_days"`
}

type Purchase struct {
	ID          int64  `json:"id"`
	StudentID   int64  `json:"student_id"`
	PackageID   int64  `json:"package_id"`
	PackageName string `json:"package_name"`
	StudentName string `json:"student_name"`
	PurchaseDate string `json:"purchase_date"`
	ExpireDate  string `json:"expire_date"`
}

type CheckIn struct {
	ID         int64  `json:"id"`
	StudentID  int64  `json:"student_id"`
	StudentName string `json:"student_name"`
	CheckDate  string `json:"check_date"`
}

type CheckInRank struct {
	StudentID   int64  `json:"student_id"`
	StudentName string `json:"student_name"`
	Count       int    `json:"count"`
}

type ExpireWarning struct {
	StudentID    int64  `json:"student_id"`
	StudentName  string `json:"student_name"`
	PackageName  string `json:"package_name"`
	ExpireDate   string `json:"expire_date"`
	DaysLeft     int    `json:"days_left"`
}

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./wuguan.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables()
	insertSeedData()
}

func createTables() {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			join_date TEXT NOT NULL,
			project TEXT NOT NULL,
			status TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS packages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			price INTEGER NOT NULL,
			valid_days INTEGER NOT NULL
		);

		CREATE TABLE IF NOT EXISTS purchases (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			package_id INTEGER NOT NULL,
			purchase_date TEXT NOT NULL,
			expire_date TEXT NOT NULL,
			FOREIGN KEY (student_id) REFERENCES students(id),
			FOREIGN KEY (package_id) REFERENCES packages(id)
		);

		CREATE TABLE IF NOT EXISTS checkins (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			check_date TEXT NOT NULL,
			FOREIGN KEY (student_id) REFERENCES students(id)
		);
	`)
	if err != nil {
		log.Fatal(err)
	}
}

func insertSeedData() {
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM packages").Scan(&count)
	if count > 0 {
		return
	}

	seedPackages := []Package{
		{Name: "月卡", Price: 30000, ValidDays: 30},
		{Name: "季卡", Price: 80000, ValidDays: 90},
		{Name: "半年卡", Price: 150000, ValidDays: 180},
		{Name: "年卡", Price: 280000, ValidDays: 365},
	}

	for _, p := range seedPackages {
		_, err := DB.Exec("INSERT INTO packages (name, price, valid_days) VALUES (?, ?, ?)",
			p.Name, p.Price, p.ValidDays)
		if err != nil {
			log.Println("插入套餐数据失败:", err)
		}
	}

	seedStudents := []Student{
		{Name: "张三", Phone: "13800138001", JoinDate: time.Now().Format("2006-01-02"), Project: "散打", Status: "在籍"},
		{Name: "李四", Phone: "13800138002", JoinDate: time.Now().Format("2006-01-02"), Project: "太极", Status: "在籍"},
		{Name: "王五", Phone: "13800138003", JoinDate: time.Now().Format("2006-01-02"), Project: "搏击", Status: "在籍"},
	}

	for _, s := range seedStudents {
		_, err := DB.Exec("INSERT INTO students (name, phone, join_date, project, status) VALUES (?, ?, ?, ?, ?)",
			s.Name, s.Phone, s.JoinDate, s.Project, s.Status)
		if err != nil {
			log.Println("插入学员数据失败:", err)
		}
	}
}

func parseDate(dateStr string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", dateStr, time.Local)
}

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}
