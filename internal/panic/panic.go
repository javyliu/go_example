package panic

import "os"

func TPanic() {
	// panic("a problem")

	_, err := os.Create("/tmp1/file")
	if err != nil {
		panic(err)

	}
}
