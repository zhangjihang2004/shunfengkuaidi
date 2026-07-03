package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:4ay1nkal3u8ed77y@tcp(115.190.199.230:3306)/?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("connect error: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("ping error: %v", err)
	}
	fmt.Println("✓ 数据库连接成功!")

	// 检查数据库是否存在
	rows, err := db.Query("SHOW DATABASES LIKE 'smart_cabinet_%'")
	if err != nil {
		log.Fatalf("query databases error: %v", err)
	}
	defer rows.Close()

	var dbs []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		dbs = append(dbs, name)
	}
	if len(dbs) > 0 {
		fmt.Printf("✓ 已存在的数据库: %v\n", dbs)
	} else {
		fmt.Println("✗ 需要先初始化数据库，运行 deploy/init_external.sql")
	}
}
