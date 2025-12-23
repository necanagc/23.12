package main 

import (
	"fmt"
)

// на вход подаются целые числа
// до второго знака после запятой
// целые числа


func del(n1 int, n2 int) (float64, bool){
	

	if (n2==0) {
		return 0, false
		
	} else {

		
		res := float64(res1) / float64(res2)

		return res, true
	}
}
func main(){
	var n1, n2 int
	fmt.Scan(%n1, %n2)
	res1, res2 := del(n1, n2)
	fmt.Printf("%.2f %v", res2)
}