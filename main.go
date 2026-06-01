package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func main() {
	port := flag.Int("port", 7164, "服务器端口")
	flag.Parse()

	InitDB()
	defer DB.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./index.html")
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/api/students", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		switch r.Method {
		case "GET":
			GetStudents(w, r)
		case "POST":
			AddStudent(w, r)
		default:
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/students/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		switch r.Method {
		case "PUT":
			UpdateStudent(w, r)
		case "DELETE":
			DeleteStudent(w, r)
		default:
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/packages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		switch r.Method {
		case "GET":
			GetPackages(w, r)
		case "POST":
			AddPackage(w, r)
		default:
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/packages/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		switch r.Method {
		case "PUT":
			UpdatePackage(w, r)
		case "DELETE":
			DeletePackage(w, r)
		default:
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/purchases", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		switch r.Method {
		case "GET":
			GetPurchases(w, r)
		case "POST":
			AddPurchase(w, r)
		default:
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/checkins", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		switch r.Method {
		case "GET":
			GetCheckIns(w, r)
		case "POST":
			DoCheckIn(w, r)
		default:
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/checkin-rank", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		if r.Method == "GET" {
			GetCheckInRank(w, r)
		} else {
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	mux.HandleFunc("/api/expire-warnings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			handleOptions(w, r)
			return
		}
		if r.Method == "GET" {
			GetExpireWarnings(w, r)
		} else {
			jsonResponse(w, 405, "方法不允许", nil)
		}
	})

	addr := fmt.Sprintf("localhost:%d", *port)
	fmt.Printf("武馆管理系统启动成功，访问地址: http://%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func init() {
	_ = strings.TrimPrefix
}
