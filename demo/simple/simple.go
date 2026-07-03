package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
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

func main() {
	var configFile = flag.String("f", "etc/simple.yaml", "config file")
	flag.Parse()

	var c Config
	conf.MustLoad(*configFile, &c)
	logx.MustSetup(c.Log)

	dbUser, err := sql.Open("mysql", c.DataSource)
	if err != nil {
		logx.Fatalf("connect user db error: %v", err)
	}
	dbCabinet, err := sql.Open("mysql", c.DataSourceCabinet)
	if err != nil {
		logx.Fatalf("connect cabinet db error: %v", err)
	}
	dbPackage, err := sql.Open("mysql", c.DataSourcePackage)
	if err != nil {
		logx.Fatalf("connect package db error: %v", err)
	}
	rds := redis.MustNewRedis(c.Redis)

	server := rest.MustNewServer(rest.RestConf{
		Host: c.Host,
		Port: c.Port,
	})
	defer server.Stop()

	registerHandlers(server, dbUser, dbCabinet, dbPackage, rds)

	logx.Infof("Starting server at %s:%d...", c.Host, c.Port)
	server.Start()
}

func registerHandlers(server *rest.Server, dbUser, dbCabinet, dbPackage *sql.DB, rds *redis.Redis) {
	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/auth/register",
		Handler: registerHandler(dbUser),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/auth/login",
		Handler: loginHandler(dbUser),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/user/packages",
		Handler: authMiddleware(userPackagesHandler(dbPackage, rds)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/user/pickup",
		Handler: authMiddleware(userPickupHandler(dbCabinet, dbPackage, rds)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/courier/cabinets",
		Handler: authMiddleware(courierCabinetsHandler(dbCabinet)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/courier/cabinets/:id/boxes",
		Handler: authMiddleware(courierBoxesHandler(dbCabinet)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/courier/dropoff",
		Handler: authMiddleware(courierDropoffHandler(dbCabinet, dbPackage, rds)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/courier/packages",
		Handler: authMiddleware(courierPackagesHandler(dbPackage)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/admin/cabinets",
		Handler: authMiddleware(adminCreateCabinetHandler(dbCabinet)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/admin/cabinets",
		Handler: authMiddleware(adminListCabinetsHandler(dbCabinet)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodPost,
		Path:    "/api/admin/cabinets/:id/boxes",
		Handler: authMiddleware(adminAddBoxesHandler(dbCabinet)),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/admin/cabinets/:id/status",
		Handler: authMiddleware(adminCabinetStatusHandler(dbCabinet)),
	})
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{
				"code": 10003, "msg": "missing token",
			})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		claims, err := parseToken(tokenStr)
		if err != nil {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{
				"code": 10003, "msg": "invalid token",
			})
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

func registerHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		err := db.QueryRow("SELECT id FROM users WHERE phone = ?", req.Phone).Scan(&existId)
		if err == nil {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 10001, "msg": "phone already registered"})
			return
		}

		hashedPwd, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			httpx.Error(w, err)
			return
		}

		result, err := db.Exec(
			"INSERT INTO users (phone, password, nickname, role) VALUES (?, ?, ?, ?)",
			req.Phone, hashedPwd, req.Nickname, req.Role,
		)
		if err != nil {
			httpx.Error(w, err)
			return
		}
		id, _ := result.LastInsertId()
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": id})
	}
}

func loginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		err := db.QueryRow("SELECT id, phone, password, nickname, role FROM users WHERE phone = ?", req.Phone).
			Scan(&id, &phone, &hashedPwd, &nickname, &role)
		if err != nil {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 10002, "msg": "password wrong"})
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(req.Password))
		if err != nil {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 10002, "msg": "password wrong"})
			return
		}

		token, err := generateToken(id, phone, nickname, role)
		if err != nil {
			httpx.Error(w, err)
			return
		}

		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
			"code": 0, "msg": "success",
			"data": map[string]interface{}{
				"userId":   id, "phone": phone, "nickname": nickname, "role": role, "token": token,
			},
		})
	}
}

func userPackagesHandler(db *sql.DB, rds *redis.Redis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		phone := r.Context().Value("phone").(string)
		rows, err := db.Query(`
			SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at
			FROM packages WHERE user_phone = ? ORDER BY stored_at DESC`, phone)
		if err != nil {
			httpx.Error(w, err)
			return
		}
		defer rows.Close()

		var list []map[string]interface{}
		for rows.Next() {
			var id, courierId, cabinetId, boxId int64
			var trackingNo, userPhone, pickupCode string
			var status int
			var storedAt time.Time
			var pickedAt *time.Time
			if err := rows.Scan(&id, &trackingNo, &courierId, &userPhone, &cabinetId, &boxId, &pickupCode, &status, &storedAt, &pickedAt); err != nil {
				httpx.Error(w, err)
				return
			}
			item := map[string]interface{}{
				"id": id, "trackingNo": trackingNo, "courierId": courierId, "userPhone": userPhone,
				"cabinetId": cabinetId, "boxId": boxId, "pickupCode": pickupCode, "status": status,
				"storedAt": storedAt.Format(time.RFC3339),
			}
			if pickedAt != nil {
				item["pickedAt"] = pickedAt.Format(time.RFC3339)
			}
			list = append(list, item)
		}
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
	}
}

func userPickupHandler(dbCabinet, dbPackage *sql.DB, rds *redis.Redis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PickupCode string `json:"pickupCode"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}

		var id, cabinetId, boxId int64
		var trackingNo string
		var status int
		err := dbPackage.QueryRow(
			"SELECT id, tracking_no, cabinet_id, box_id, status FROM packages WHERE pickup_code = ?", req.PickupCode).
			Scan(&id, &trackingNo, &cabinetId, &boxId, &status)
		if err != nil {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 30001, "msg": "pickup code invalid"})
			return
		}
		if status == 1 {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 30002, "msg": "package already picked"})
			return
		}

		_, err = dbCabinet.Exec("UPDATE boxes SET status = 0 WHERE id = ?", boxId)
		if err != nil {
			logx.Errorf("release box error: %v", err)
		}

		_, err = dbPackage.Exec("UPDATE packages SET status = 1, picked_at = NOW() WHERE id = ?", id)
		if err != nil {
			httpx.Error(w, err)
			return
		}

		rds.Del(fmt.Sprintf("pickup:%s", req.PickupCode))

		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
			"code": 0, "msg": "success", "data": map[string]interface{}{"success": true, "trackingNo": trackingNo},
		})
	}
}

func courierCabinetsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, name, address, status, created_at FROM cabinets WHERE status = 1")
		if err != nil {
			httpx.Error(w, err)
			return
		}
		defer rows.Close()

		var list []map[string]interface{}
		for rows.Next() {
			var id int64
			var name, address string
			var status int
			var createdAt time.Time
			if err := rows.Scan(&id, &name, &address, &status, &createdAt); err != nil {
				httpx.Error(w, err)
				return
			}
			list = append(list, map[string]interface{}{
				"id": id, "name": name, "address": address, "status": status,
			})
		}
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
	}
}

func courierBoxesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		cabinetId, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}
		rows, err := db.Query(
			"SELECT id, cabinet_id, box_no, size, status FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId)
		if err != nil {
			httpx.Error(w, err)
			return
		}
		defer rows.Close()

		var list []map[string]interface{}
		for rows.Next() {
			var id, cId, size, status int64
			var boxNo string
			if err := rows.Scan(&id, &cId, &boxNo, &size, &status); err != nil {
				httpx.Error(w, err)
				return
			}
			list = append(list, map[string]interface{}{
				"id": id, "cabinetId": cId, "boxNo": boxNo, "size": size, "status": status,
			})
		}
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
	}
}

func courierDropoffHandler(dbCabinet, dbPackage *sql.DB, rds *redis.Redis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courierId := r.Context().Value("userId").(int64)
		var req struct {
			TrackingNo string `json:"trackingNo"`
			UserPhone  string `json:"userPhone"`
			CabinetId  int64  `json:"cabinetId"`
			BoxId      int64  `json:"boxId"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}

		var existId int64
		dbPackage.QueryRow("SELECT id FROM packages WHERE tracking_no = ?", req.TrackingNo).Scan(&existId)
		if existId > 0 {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 30003, "msg": "tracking no already exists"})
			return
		}

		result, err := dbCabinet.Exec("UPDATE boxes SET status = 1 WHERE id = ? AND status = 0", req.BoxId)
		if err != nil {
			httpx.Error(w, err)
			return
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 20002, "msg": "box occupied"})
			return
		}

		pickupCode := generatePickupCode()
		for i := 0; i < 3; i++ {
			key := fmt.Sprintf("pickup:%s", pickupCode)
			exist, _ := rds.Exists(key)
			if !exist {
				var checkId int64
				dbPackage.QueryRow("SELECT id FROM packages WHERE pickup_code = ?", pickupCode).Scan(&checkId)
				if checkId == 0 {
					break
				}
			}
			pickupCode = generatePickupCode()
		}

		res, err := dbPackage.Exec(`
			INSERT INTO packages (tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status)
			VALUES (?, ?, ?, ?, ?, ?, 0)`,
			req.TrackingNo, courierId, req.UserPhone, req.CabinetId, req.BoxId, pickupCode)
		if err != nil {
			dbCabinet.Exec("UPDATE boxes SET status = 0 WHERE id = ?", req.BoxId)
			httpx.Error(w, err)
			return
		}
		packageId, _ := res.LastInsertId()

		rds.Setex(fmt.Sprintf("pickup:%s", pickupCode), int64(7*24*3600), fmt.Sprintf("%d", packageId))

		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
			"code": 0, "msg": "success",
			"data": map[string]interface{}{"packageId": packageId, "pickupCode": pickupCode},
		})
	}
}

func courierPackagesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courierId := r.Context().Value("userId").(int64)
		rows, err := db.Query(`
			SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at
			FROM packages WHERE courier_id = ? ORDER BY stored_at DESC`, courierId)
		if err != nil {
			httpx.Error(w, err)
			return
		}
		defer rows.Close()

		var list []map[string]interface{}
		for rows.Next() {
			var id, cId, cabinetId, boxId int64
			var trackingNo, userPhone, pickupCode string
			var status int
			var storedAt time.Time
			var pickedAt *time.Time
			if err := rows.Scan(&id, &trackingNo, &cId, &userPhone, &cabinetId, &boxId, &pickupCode, &status, &storedAt, &pickedAt); err != nil {
				httpx.Error(w, err)
				return
			}
			item := map[string]interface{}{
				"id": id, "trackingNo": trackingNo, "courierId": cId, "userPhone": userPhone,
				"cabinetId": cabinetId, "boxId": boxId, "pickupCode": pickupCode, "status": status,
				"storedAt": storedAt.Format(time.RFC3339),
			}
			if pickedAt != nil {
				item["pickedAt"] = pickedAt.Format(time.RFC3339)
			}
			list = append(list, item)
		}
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
	}
}

func adminCreateCabinetHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name    string `json:"name"`
			Address string `json:"address"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}

		result, err := db.Exec("INSERT INTO cabinets (name, address, status) VALUES (?, ?, 1)", req.Name, req.Address)
		if err != nil {
			httpx.Error(w, err)
			return
		}
		id, _ := result.LastInsertId()
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
			"code": 0, "msg": "success",
			"data": map[string]interface{}{"id": id, "name": req.Name, "address": req.Address, "status": 1},
		})
	}
}

func adminListCabinetsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, name, address, status, created_at FROM cabinets WHERE status = 1")
		if err != nil {
			httpx.Error(w, err)
			return
		}
		defer rows.Close()

		var list []map[string]interface{}
		for rows.Next() {
			var id int64
			var name, address string
			var status int
			var createdAt time.Time
			if err := rows.Scan(&id, &name, &address, &status, &createdAt); err != nil {
				httpx.Error(w, err)
				return
			}
			list = append(list, map[string]interface{}{
				"id": id, "name": name, "address": address, "status": status,
			})
		}
		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success", "data": list})
	}
}

func adminAddBoxesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		cabinetId, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}

		var req struct {
			Boxes []struct {
				BoxNo string `json:"boxNo"`
				Size  int    `json:"size"`
			} `json:"boxes"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}

		for _, box := range req.Boxes {
			_, err := db.Exec("INSERT INTO boxes (cabinet_id, box_no, size, status) VALUES (?, ?, ?, 0)",
				cabinetId, box.BoxNo, box.Size)
			if err != nil {
				logx.Errorf("insert box error: %v", err)
			}
		}

		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{"code": 0, "msg": "success"})
	}
}

func adminCabinetStatusHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		cabinetId, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.WriteJson(w, http.StatusBadRequest, map[string]interface{}{"code": 40001, "msg": "param error"})
			return
		}

		var total, free, occupied int
		db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ?", cabinetId).Scan(&total)
		db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId).Scan(&free)
		db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 1", cabinetId).Scan(&occupied)

		httpx.WriteJson(w, http.StatusOK, map[string]interface{}{
			"code": 0, "msg": "success",
			"data": map[string]interface{}{"total": total, "free": free, "occupied": occupied},
		})
	}
}

func generatePickupCode() string {
	return fmt.Sprintf("%06d", rand.New(rand.NewSource(time.Now().UnixNano())).Intn(1000000))
}
