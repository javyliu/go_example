package timers

import (
	"fmt"
	"time"
)

func TTimers() {
	fmt.Println("-----------------------------")
	timer1 := time.NewTimer(2 * time.Second)
	<-timer1.C

	fmt.Println("Timer 1 expired")

	timer2 := time.NewTimer(1 * time.Second)

	go func() {
		<-timer2.C
		fmt.Println("Timer 2 expired")
	}()

	time.Sleep(2 * time.Second) // Wait for timer2 to expire
	stop2 := timer2.Stop()
	if stop2 {
		fmt.Println("Timer 2 stopped before expiration")
	} else {
		fmt.Println("Timer 2 was already expired")
	}
	time.Sleep(3 * time.Second) // Wait to ensure all timers complete
}

func TTickers() {
	fmt.Println("-----------------------------")
	ticker := time.NewTicker(1 * time.Second)

	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				fmt.Println("stopping ticker")
				return
			case t := <-ticker.C:
				fmt.Println("Ticker ticked at", t)
			}
		}
	}()

	time.Sleep(10 * time.Second)
	ticker.Stop()
	done <- true
	fmt.Println("Ticker stopped after 10 seconds")
}

func TNormal() {
	fmt.Println("-----------------------------")
	now := time.Now()
	fmt.Println(now)

	then := time.Date(2025, 07, 01, 0, 0, 0, 0, time.UTC)
	fmt.Println(then)
	fmt.Println(then.Sub(now))
	fmt.Println(then.Year(), then.Month(), then.Day(), then.Hour(), then.Minute(), then.Second())
	fmt.Println(then.Format("02 Jan 2006 15:04:05 Monday"))

	p := fmt.Println
	p(then.Nanosecond())
	p(then.Location())
	p(then.Weekday())

	p(then.After(now))
	p(then.Before(now))
	p(then.Equal(now))

	fmt.Println("------------diff-----------")
	diff := now.Sub(then)
	fmt.Println(diff)
	fmt.Println(diff.Hours())
	fmt.Println(diff.Minutes())
	fmt.Println(diff.Seconds())
	fmt.Println(diff.Milliseconds())
	fmt.Println(diff.Microseconds())
	fmt.Println(diff.Nanoseconds())
}

func TEpoch() {
	fmt.Println("-----------------------------")
	t := time.Unix(0, 0)
	fmt.Println(t)
	fmt.Println(t.Unix())
	fmt.Println(t.UnixNano())
	fmt.Println(t.UnixMicro())
	fmt.Println(t.UnixMilli())

	now := time.Now()
	fmt.Println(now)
	fmt.Println(now.Unix())      // seconds
	fmt.Println(now.UnixMilli()) // 毫秒
	fmt.Println(now.UnixMicro()) // 微秒
	fmt.Println(now.UnixNano())  // 纳秒
}

func TFormat() {
	fmt.Println("-----------------------------")
	fmt.Println(time.Now(), "//time.Now()")
	fmt.Println(time.Now().Format(time.RFC3339), "//format time.RFC3339")
	fmt.Println(time.Now().Format("2006-01-02"), "//format 2006-01-02")
	fmt.Println(time.Now().Format("2006-01-02 15:04:05"), "//format 2006-01-02 15:04:05")
	fmt.Println(time.Now().Format("2006-01-02 15:04:05.000"), "//format 2006-01-02 15:04:05.000")

	t1, err := time.Parse(time.RFC3339, "2025-07-01T21:05:00+08:00")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(t1, "//parse time.RFC3339")

	fmt.Println(t1.Format("15:04"))
}
