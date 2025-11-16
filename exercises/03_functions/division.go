package main
import "errors"

func Divide(a, b float64) (float64, error){
	if b == 0{
		return 0.0, errors.New("Can not divide by 0!")
	}
	return a / b, nil
}