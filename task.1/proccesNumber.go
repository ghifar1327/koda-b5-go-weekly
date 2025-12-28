package task1

import (
	"errors"
	"fmt"
)

func processNumber(numbers []int) (err error){
	defer func (){
		if r := recover(); r != nil{
			fmt.Println("recover from panic", r)
		}
	}()
	if numbers == nil {
		return errors.New("Non data Provided")
	}
	if len(numbers) == 0 {
		panic("Empty List Provided")
	}
	for i, n := range numbers{
		i++
		fmt.Printf("%d. %d X 2 = %d\n",i ,n ,n * 2)
	}
	return nil
}