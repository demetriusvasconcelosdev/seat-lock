package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"plateia/adapters"
	"plateia/application"
	"plateia/domain"
	"regexp"
	"time"
)

func code(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
func respond(c *gin.Context, e error, status int, v any) {
	if e == nil {
		c.JSON(status, v)
		return
	}
	i := map[error]int{domain.Missing: 404, domain.Expired: 410, domain.Conflict: 409}[e]
	if i == 0 {
		log.Print(e)
		c.JSON(503, gin.H{"detail": "Serviço indisponível"})
		return
	}
	c.JSON(i, gin.H{"detail": e.Error()})
}
func token(c *gin.Context) string {
	var q struct{ Token string }
	if c.ShouldBindJSON(&q) != nil || len(q.Token) != 32 {
		c.JSON(422, gin.H{"detail": "Token inválido"})
		return ""
	}
	return q.Token
}
func main() {
	client := http.Client{Timeout: 5 * time.Second}
	res, e := client.Get("http://127.0.0.1:8082/sessions/jazz")
	if e != nil {
		log.Fatal(e)
	}
	var prices struct{ Premium, Standard int }
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&prices) != nil || prices.Standard < 1 || prices.Premium < prices.Standard {
		log.Fatal("tabela inválida")
	}
	res.Body.Close()
	store, e := adapters.Open("lab:localdemo@tcp(127.0.0.1:13306)/lab", prices.Premium, prices.Standard)
	if e != nil {
		log.Fatal(e)
	}
	app := application.Sales{Inventory: store, Clock: func() int64 { return time.Now().Unix() }, Code: code}
	r := gin.New()
	r.Use(gin.Recovery())
	r.SetTrustedProxies(nil)
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/seats", func(c *gin.Context) {
		seats, e := store.Available()
		out := []gin.H{}
		for _, s := range seats {
			out = append(out, gin.H{"code": s.Code, "state": s.State(app.Clock()), "price": s.Price})
		}
		respond(c, e, 200, out)
	})
	pattern := regexp.MustCompile("^[A-E][1-8]$")
	r.POST("/holds", func(c *gin.Context) {
		var q struct{ Seat string }
		if c.ShouldBindJSON(&q) != nil || !pattern.MatchString(q.Seat) {
			c.JSON(422, gin.H{"detail": "Poltrona inválida"})
			return
		}
		s, e := app.Hold(q.Seat)
		respond(c, e, 201, gin.H{"seat": s.Code, "expires": s.Expires, "token": s.Token})
	})
	r.POST("/release", func(c *gin.Context) {
		if t := token(c); t != "" {
			respond(c, app.Release(t), 200, gin.H{"released": true})
		}
	})
	r.POST("/tickets", func(c *gin.Context) {
		if t := token(c); t != "" {
			s, e := app.Buy(t)
			respond(c, e, 200, gin.H{"seat": s.Code, "ticket": s.Ticket, "price": s.Price})
		}
	})
	log.Fatal(r.Run("127.0.0.1:8081"))
}
