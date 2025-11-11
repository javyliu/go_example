package httpclient

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"net/http"
	"time"
)

func THttpClient() {

	url := flag.String("url", "https://google.com", "a string")
	flag.Parse()
	fmt.Println("url:", *url)

	fmt.Println("--------------------")

	// var resp *http.Response
	// var err error

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error)
	okres := make(chan *http.Response)
	go func() {

		resp, err := http.Get(*url)
		if err != nil {
			fmt.Println("error:", err)
			// panic(err)
			done <- err
		}
		okres <- resp
	}()

	fmt.Println("====================")

	select {
	case <-ctx.Done():
		fmt.Println("timeout")
	case err := <-done:
		fmt.Println("error:", err)
	case res := <-okres:
		fmt.Println("res:", res)
		defer res.Body.Close()
		fmt.Println("response status:", res.Status, "resp:", res)
		scanner := bufio.NewScanner(res.Body)
		for i := 0; scanner.Scan() && i < 10; i++ {
			fmt.Println(i, " : ", scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}

}

// TClient test http client with timeout.
func TClient() {
	url := flag.String("url", "https://google.com", "a url string")
	flag.Parse()

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest("GET", *url, nil)
	if err != nil {
		fmt.Println("1 error:", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("2 error:", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("response status:", resp.Status)
	scanner := bufio.NewScanner(resp.Body)
	// scanner.Split(bufio.ScanLines)
	buf := make([]byte, 1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	// for i := 0; scanner.Scan() && i < 100; i++ {
	// 	fmt.Println(i, " : ", scanner.Text())
	// }
	if err := scanner.Err(); err != nil {
		fmt.Println("3 error:", err)
	}
}
