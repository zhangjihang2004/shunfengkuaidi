package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func checkTables(db *sql.DB, dbName string, tables []string) {
	fmt.Printf("\n=== 检查 %s ===\n", dbName)
	for _, table := range tables {
		var count int
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = '%s' AND table_name = '%s'", dbName, table)).Scan(&count)
		if err != nil {
			log.Printf("  ✗ %s: 检查错误: %v", table, err)
			continue
		}
		if count > 0 {
			var rowCount int
			db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s.%s", dbName, table)).Scan(&rowCount)
			fmt.Printf("  ✓ %s: 存在 (%d 行)\n", table, rowCount)
		} else {
			fmt.Printf("  ✗ %s: 不存在\n", table)
		}
	}
}

func main() {
	dsn := "root:4ay1nkal3u8ed77y@tcp(115.190.199.230:3306)/?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("connect error: %v", err)
	}
	defer db.Close()

	checkTables(db, "smart_cabinet_user", []string{"users"})
	checkTables(db, "smart_cabinet_cabinet", []string{"cabinets", "boxes"})
	checkTables(db, "smart_cabinet_package", []string{"packages"})
}
