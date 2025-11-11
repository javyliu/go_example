package errors

import (
	"errors"
	"fmt"
)

func f(arg int) (int, error) {
	switch arg {
	case 42:
		return -1, errors.New("can't work with 42")
	case 7:
		return -1, &argError{arg, "can't work with 7"}
	}

	return arg + 3, nil
}

var ErrOutOfTea = fmt.Errorf("no more tea available")
var ErrPower = fmt.Errorf("can't boil water")

func makeTea(arg int) error {
	switch arg {
	case 2:
		return ErrOutOfTea
	case 4:
		return fmt.Errorf("making tea : %w", ErrPower)
	}
	return nil
}

type argError struct {
	arg     int
	message string
}

func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.message)
}

func TErrors() {
	fmt.Println("--------------------------")

	for _, i := range []int{7, 42, 9} {
		if r, e := f(i); e != nil {
			fmt.Println("f failed:", e)
		} else {
			fmt.Println("f worked:", r)
		}
	}

	for i := range 5 {
		if err := makeTea(i); err != nil {
			if errors.Is(err, ErrOutOfTea) {
				fmt.Println("we should buy new tea!")
			} else if errors.Is(err, ErrPower) {
				fmt.Println("now it is dark. We can't boil water!")
			} else {
				fmt.Printf("unknown error: %s\n", err)
			}
			continue
		}
		fmt.Println("tea is ready!")
	}

	fmt.Println("--------------------------")
	_, err := f(7)
	var ae *argError

	if errors.As(err, &ae) {
		fmt.Println(ae.arg)
		fmt.Println(ae.message)
	} else {
		fmt.Println("err doesn't match argError type	")
	}

}
