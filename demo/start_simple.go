package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"golang.org/x/crypto/bcrypt"
	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	Name              string
	Host              string
	Port              int
	Log               logx.LogConf
	DataSource        string
	DataSourceCabinet string
	DataSourcePackage string
	Redis             redis.RedisConf
}

type Claims struct {
	UserId   int64  `json:"userId"`
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
	Role     int    `json:"role"`
	jwt.RegisteredClaims
}

var secretKey = []byte("smart-cabinet-secret-key-2024")

var dbUser, dbCabinet, dbPackage *sql.DB
var rds *redis.Redis

func main() {
	var c Config
	conf.MustLoad("simple/etc/simple.yaml", &c)
	logx.MustSetup(c.Log)

	var err error
	dbUser, err = sql.Open("mysql", c.DataSource)
	if err != nil {
		logx.Fatalf("connect user db error: %v", err)
	}
	dbCabinet, err = sql.Open("mysql", c.DataSourceCabinet)
	if err != nil {
		logx.Fatalf("connect cabinet db error: %v", err)
	}
	dbPackage, err = sql.Open("mysql", c.DataSourcePackage)
	if err != nil {
		logx.Fatalf("connect package db error: %v", err)
	}
	rds = redis.MustNewRedis(c.Redis)

	server := rest.MustNewServer(rest.RestConf{
		Host: c.Host,
		Port: c.Port,
	})
	defer server.Stop()

	registerHandlers(server)

	go func() {
		time.Sleep(500 * time.Millisecond)
		fmt.Println("\n══════════════════════════════════════════════════════════")
		fmt.Println("  🚀 智能快递柜系统已启动!")
		fmt.Printf("  📡 API 地址: http://%s:%d\n", c.Host, c.Port)
		fmt.Println("  📖 使用说明: 用 apidoc/demo.http 测试接口")
		fmt.Println("══════════════════════════════════════════════════════════\n")
		runDemo()
	}()

	logx.Infof("Starting server at %s:%d...", c.Host, c.Port)
	server.Start()
}

func registerHandlers(server *rest.Server) {
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/auth/register", Handler: registerHandler})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/auth/login", Handler: loginHandler})
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/user/packages", Handler: authMiddleware(userPackagesHandler)})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/user/pickup", Handler: authMiddleware(userPickupHandler)})
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/courier/cabinets", Handler: authMiddleware(courierCabinetsHandler)})
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/courier/cabinets/:id/boxes", Handler: authMiddleware(courierBoxesHandler)})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/courier/dropoff", Handler: authMiddleware(courierDropoffHandler)})
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/courier/packages", Handler: authMiddleware(courierPackagesHandler)})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/admin/cabinets", Handler: authMiddleware(adminCreateCabinetHandler)})
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/admin/cabinets", Handler: authMiddleware(adminListCabinetsHandler)})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/admin/cabinets/:id/boxes", Handler: authMiddleware(adminAddBoxesHandler)})
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/admin/cabinets/:id/status", Handler: authMiddleware(adminCabinetStatusHandler)})
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{"code": 10003, "msg": "missing token"})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		claims, err := parseToken(tokenStr)
		if err != nil {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{"code": 10003, "msg": "invalid token"})
			return
		}
		ctx := context.WithValue(r.Context(), "userId", claims.UserId)
		ctx = context.WithValue(ctx, "phone", claims.Phone)
		ctx = context.WithValue(ctx, "nickname", claims.Nickname)
		ctx = context.WithValue(ctx, "role", claims.Role)
		next(w, r.WithContext(ctx))
	}
}

func generateToken(userId int64, phone, nickname string, role int) (string, error) {
	now := time.Now()
	claims := Claims{
		UserId:   userId,
		Phone:    phone,
		Nickname: nickname,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "smart-cabinet",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func parseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
		Role     int    `json:"role"`
	}
	if err := httpx.Parse(r, &req); err != nil {
		httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
		return
	}
	var existId int64
	dbUser.QueryRow("SELECT id FROM users WHERE phone = ?", req.Phone).Scan(&existId)
	if existId > 0 {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 10001, "msg": "phone already registered"})
		return
	}
	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	result, _ := dbUser.Exec("INSERT INTO users (phone, password, nickname, role) VALUES (?, ?, ?, ?)",
		req.Phone, hashedPwd, req.Nickname, req.Role)
	id, _ := result.LastInsertId()
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": id})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := httpx.Parse(r, &req); err != nil {
		httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
		return
	}
	var id int64
	var phone, nickname, hashedPwd string
	var role int
	err := dbUser.QueryRow("SELECT id, phone, password, nickname, role FROM users WHERE phone = ?", req.Phone).
		Scan(&id, &phone, &hashedPwd, &nickname, &role)
	if err != nil {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 10002, "msg": "password wrong"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(req.Password)) != nil {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 10002, "msg": "password wrong"})
		return
	}
	token, _ := generateToken(id, phone, nickname, role)
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
		"code": 0, "msg": "success",
		"data": map[string]interface{}{"userId": id, "phone": phone, "nickname": nickname, "role": role, "token": token},
	})
}

func userPackagesHandler(w http.ResponseWriter, r *http.Request) {
	phone := r.Context().Value("phone").(string)
	rows, _ := dbPackage.Query(`
		SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at
		FROM packages WHERE user_phone = ? ORDER BY stored_at DESC`, phone)
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, courierId, cabinetId, boxId int64
		var trackingNo, userPhone, pickupCode string
		var status int
		var storedAt time.Time
		var pickedAt *time.Time
		rows.Scan(&id, &trackingNo, &courierId, &userPhone, &cabinetId, &boxId, &pickupCode, &status, &storedAt, &pickedAt)
		item := map[string]interface{}{
			"id": id, "trackingNo": trackingNo, "status": status, "storedAt": storedAt.Format(time.RFC3339),
		}
		if pickedAt != nil {
			item["pickedAt"] = pickedAt.Format(time.RFC3339)
		}
		list = append(list, item)
	}
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
}

func userPickupHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PickupCode string `json:"pickupCode"`
	}
	httpx.Parse(r, &req)
	var id, cabinetId, boxId int64
	var trackingNo string
	var status int
	err := dbPackage.QueryRow("SELECT id, tracking_no, cabinet_id, box_id, status FROM packages WHERE pickup_code = ?", req.PickupCode).
		Scan(&id, &trackingNo, &cabinetId, &boxId, &status)
	if err != nil {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 30001, "msg": "pickup code invalid"})
		return
	}
	if status == 1 {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 30002, "msg": "package already picked"})
		return
	}
	dbCabinet.Exec("UPDATE boxes SET status = 0 WHERE id = ?", boxId)
	dbPackage.Exec("UPDATE packages SET status = 1, picked_at = NOW() WHERE id = ?", id)
	rds.Del(fmt.Sprintf("pickup:%s", req.PickupCode))
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": map[string]interface{}{"success": true, "trackingNo": trackingNo}})
}

func courierCabinetsHandler(w http.ResponseWriter, r *http.Request) {
	rows, _ := dbCabinet.Query("SELECT id, name, address, status FROM cabinets WHERE status = 1")
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id int64
		var name, address string
		var status int
		rows.Scan(&id, &name, &address, &status)
		list = append(list, map[string]interface{}{"id": id, "name": name, "address": address, "status": status})
	}
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
}

func courierBoxesHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	cabinetId, _ := strconv.ParseInt(idStr, 10, 64)
	rows, _ := dbCabinet.Query("SELECT id, cabinet_id, box_no, size, status FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId)
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, cId, size, status int64
		var boxNo string
		rows.Scan(&id, &cId, &boxNo, &size, &status)
		list = append(list, map[string]interface{}{"id": id, "boxNo": boxNo, "size": size, "status": status})
	}
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
}

func courierDropoffHandler(w http.ResponseWriter, r *http.Request) {
	courierId := r.Context().Value("userId").(int64)
	var req struct {
		TrackingNo string `json:"trackingNo"`
		UserPhone  string `json:"userPhone"`
		CabinetId  int64  `json:"cabinetId"`
		BoxId      int64  `json:"boxId"`
	}
	httpx.Parse(r, &req)

	var existId int64
	dbPackage.QueryRow("SELECT id FROM packages WHERE tracking_no = ?", req.TrackingNo).Scan(&existId)
	if existId > 0 {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 30003, "msg": "tracking no already exists"})
		return
	}

	result, _ := dbCabinet.Exec("UPDATE boxes SET status = 1 WHERE id = ? AND status = 0", req.BoxId)
	affected, _ := result.RowsAffected()
	if affected == 0 {
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 20002, "msg": "box occupied"})
		return
	}

	pickupCode := generatePickupCode()
	res, _ := dbPackage.Exec(`
		INSERT INTO packages (tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status)
		VALUES (?, ?, ?, ?, ?, ?, 0)`,
		req.TrackingNo, courierId, req.UserPhone, req.CabinetId, req.BoxId, pickupCode)
	packageId, _ := res.LastInsertId()
	rds.Setex(fmt.Sprintf("pickup:%s", pickupCode), int64(7*24*3600), fmt.Sprintf("%d", packageId))

	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
		"code": 0, "msg": "success",
		"data": map[string]interface{}{"packageId": packageId, "pickupCode": pickupCode},
	})
}

func courierPackagesHandler(w http.ResponseWriter, r *http.Request) {
	courierId := r.Context().Value("userId").(int64)
	rows, _ := dbPackage.Query(`
		SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at
		FROM packages WHERE courier_id = ? ORDER BY stored_at DESC`, courierId)
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, cId, cabinetId, boxId int64
		var trackingNo, userPhone, pickupCode string
		var status int
		var storedAt time.Time
		var pickedAt *time.Time
		rows.Scan(&id, &trackingNo, &cId, &userPhone, &cabinetId, &boxId, &pickupCode, &status, &storedAt, &pickedAt)
		item := map[string]interface{}{
			"id": id, "trackingNo": trackingNo, "status": status, "storedAt": storedAt.Format(time.RFC3339),
		}
		if pickedAt != nil {
			item["pickedAt"] = pickedAt.Format(time.RFC3339)
		}
		list = append(list, item)
	}
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
}

func adminCreateCabinetHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		Address string `json:"address"`
	}
	httpx.Parse(r, &req)
	result, _ := dbCabinet.Exec("INSERT INTO cabinets (name, address, status) VALUES (?, ?, 1)", req.Name, req.Address)
	id, _ := result.LastInsertId()
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
		"code": 0, "msg": "success",
		"data": map[string]interface{}{"id": id, "name": req.Name, "address": req.Address, "status": 1},
	})
}

func adminListCabinetsHandler(w http.ResponseWriter, r *http.Request) {
	rows, _ := dbCabinet.Query("SELECT id, name, address, status FROM cabinets WHERE status = 1")
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id int64
		var name, address string
		var status int
		rows.Scan(&id, &name, &address, &status)
		list = append(list, map[string]interface{}{"id": id, "name": name, "address": address, "status": status})
	}
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
}

func adminAddBoxesHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	cabinetId, _ := strconv.ParseInt(idStr, 10, 64)
	var req struct {
		Boxes []struct {
			BoxNo string `json:"boxNo"`
			Size  int    `json:"size"`
		} `json:"boxes"`
	}
	httpx.Parse(r, &req)
	for _, box := range req.Boxes {
		dbCabinet.Exec("INSERT INTO boxes (cabinet_id, box_no, size, status) VALUES (?, ?, ?, 0)", cabinetId, box.BoxNo, box.Size)
	}
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success"})
}

func adminCabinetStatusHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	cabinetId, _ := strconv.ParseInt(idStr, 10, 64)
	var total, free, occupied int
	dbCabinet.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ?", cabinetId).Scan(&total)
	dbCabinet.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId).Scan(&free)
	dbCabinet.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 1", cabinetId).Scan(&occupied)
	httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
		"code": 0, "msg": "success",
		"data": map[string]interface{}{"total": total, "free": free, "occupied": occupied},
	})
}

func generatePickupCode() string {
	return fmt.Sprintf("%06d", rand.New(rand.NewSource(time.Now().UnixNano())).Intn(1000000))
}

func runDemo() {
	fmt.Println("\n🤖 自动测试演示开始...")
	time.Sleep(500 * time.Millisecond)

	client := &http.Client{Timeout: 10 * time.Second}
	post := func(url string, data map[string]interface{}, token string) map[string]interface{} {
		body, _ := json.Marshal(data)
		req, _ := http.NewRequest("POST", "http://localhost:8888"+url, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			return map[string]interface{}{"error": err.Error()}
		}
		defer resp.Body.Close()
		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		return result
	}

	get := func(url string, token string) map[string]interface{} {
		req, _ := http.NewRequest("GET", "http://localhost:8888"+url, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			return map[string]interface{}{"error": err.Error()}
		}
		defer resp.Body.Close()
		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		return result
	}

	fmt.Println("\n1️⃣  注册管理员...")
	adminReg := post("/api/auth/register", map[string]interface{}{
		"phone": "13800138000", "password": "123456", "nickname": "管理员", "role": 3,
	}, "")
	fmt.Printf("   结果: %v\n", adminReg)

	fmt.Println("\n2️⃣  注册快递员...")
	courierReg := post("/api/auth/register", map[string]interface{}{
		"phone": "13800138001", "password": "123456", "nickname": "快递员小王", "role": 2,
	}, "")
	fmt.Printf("   结果: %v\n", courierReg)

	fmt.Println("\n3️⃣  注册用户...")
	userReg := post("/api/auth/register", map[string]interface{}{
		"phone": "13800138002", "password": "123456", "nickname": "用户小李", "role": 1,
	}, "")
	fmt.Printf("   结果: %v\n", userReg)

	fmt.Println("\n4️⃣  管理员登录...")
	adminLogin := post("/api/auth/login", map[string]interface{}{
		"phone": "13800138000", "password": "123456",
	}, "")
	fmt.Printf("   结果: %v\n", adminLogin)
	adminToken := ""
	if data, ok := adminLogin["data"].(map[string]interface{}); ok {
		adminToken = data["token"].(string)
	}

	fmt.Println("\n5️⃣  快递员登录...")
	courierLogin := post("/api/auth/login", map[string]interface{}{
		"phone": "13800138001", "password": "123456",
	}, "")
	fmt.Printf("   结果: %v\n", courierLogin)
	courierToken := ""
	if data, ok := courierLogin["data"].(map[string]interface{}); ok {
		courierToken = data["token"].(string)
	}

	fmt.Println("\n6️⃣  用户登录...")
	userLogin := post("/api/auth/login", map[string]interface{}{
		"phone": "13800138002", "password": "123456",
	}, "")
	fmt.Printf("   结果: %v\n", userLogin)
	userToken := ""
	if data, ok := userLogin["data"].(map[string]interface{}); ok {
		userToken = data["token"].(string)
	}

	fmt.Println("\n7️⃣  管理员创建柜机...")
	createCabinet := post("/api/admin/cabinets", map[string]interface{}{
		"name": "丰巢-某某小区1号柜", "address": "某某小区北门入口处",
	}, adminToken)
	fmt.Printf("   结果: %v\n", createCabinet)
	cabinetId := int64(0)
	if data, ok := createCabinet["data"].(map[string]interface{}); ok {
		cabinetId = int64(data["id"].(float64))
	}

	fmt.Println("\n8️⃣  管理员添加柜口...")
	addBoxes := post(fmt.Sprintf("/api/admin/cabinets/%d/boxes", cabinetId), map[string]interface{}{
		"boxes": []map[string]interface{}{
			{"boxNo": "A-01", "size": 1}, {"boxNo": "A-02", "size": 1}, {"boxNo": "A-03", "size": 2},
		},
	}, adminToken)
	fmt.Printf("   结果: %v\n", addBoxes)

	fmt.Println("\n9️⃣  管理员查看柜机状态...")
	cabinetStatus := get(fmt.Sprintf("/api/admin/cabinets/%d/status", cabinetId), adminToken)
	fmt.Printf("   结果: %v\n", cabinetStatus)

	fmt.Println("\n🔟  快递员查看柜机列表...")
	cabinets := get("/api/courier/cabinets", courierToken)
	fmt.Printf("   结果: %v\n", cabinets)

	fmt.Println("\n1️⃣1️⃣  快递员查看空闲柜口...")
	boxes := get(fmt.Sprintf("/api/courier/cabinets/%d/boxes", cabinetId), courierToken)
	fmt.Printf("   结果: %v\n", boxes)
	boxId := int64(0)
	if data, ok := boxes["data"].([]interface{}); ok && len(data) > 0 {
		boxId = int64(data[0].(map[string]interface{})["id"].(float64))
	}

	fmt.Println("\n1️⃣2️⃣  快递员投件...")
	dropoff := post("/api/courier/dropoff", map[string]interface{}{
		"trackingNo": "SF1234567890", "userPhone": "13800138002",
		"cabinetId": cabinetId, "boxId": boxId,
	}, courierToken)
	fmt.Printf("   结果: %v\n", dropoff)
	pickupCode := ""
	if data, ok := dropoff["data"].(map[string]interface{}); ok {
		pickupCode = data["pickupCode"].(string)
	}

	fmt.Println("\n1️⃣3️⃣  用户查看包裹列表...")
	userPkgs := get("/api/user/packages", userToken)
	fmt.Printf("   结果: %v\n", userPkgs)

	fmt.Println("\n1️⃣4️⃣  用户取件...")
	pickup := post("/api/user/pickup", map[string]interface{}{"pickupCode": pickupCode}, userToken)
	fmt.Printf("   结果: %v\n", pickup)

	fmt.Println("\n1️⃣5️⃣  用户再次查看包裹列表...")
	userPkgs2 := get("/api/user/packages", userToken)
	fmt.Printf("   结果: %v\n", userPkgs2)

	fmt.Println("\n══════════════════════════════════════════════════════════")
	fmt.Println("  ✅ 演示完成!")
	fmt.Println("  📮 取件码:", pickupCode)
	fmt.Println("  📡 API 服务运行中...")
	fmt.Println("  💡 按 Ctrl+C 停止")
	fmt.Println("══════════════════════════════════════════════════════════\n")

	fmt.Println("\n按回车退出演示模式（服务继续运行）...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}
