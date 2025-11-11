package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// tag 中键与值不能有空格
type Booking struct {
	Name     string     `form:"name" binding:"required"`
	CheckIn  *time.Time `form:"check_in" time_format:"2006-01-02" binding:"required"`
	CheckOut *time.Time `form:"check_out" time_format:"2006-01-02"`
}

func main() {
	router := gin.Default()
	router.POST("/book", bookingHandler)
	router.Run(":8080")
}

func bookingHandler(c *gin.Context) {
	var b Booking
	if err := c.ShouldBind(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	resp := gin.H{
		"message":  "Booking successfully",
		"name":     b.Name,
		"check_in": b.CheckIn,
	}

	if b.CheckOut != nil {
		resp["check_out"] = b.CheckOut
	}

	t1 := time.Now()
	t2 := &t1
	fmt.Printf("t1: Type: %T, value: %v\n", t1, t1)
	fmt.Printf("t2: Type: %T, value: %v\n", t2, t2)
	fmt.Println(t1, t2)
	fmt.Printf("booking: Type: %T, value: %v\n", b.CheckIn, b.CheckIn)

	c.JSON(http.StatusOK, resp)
}
