package main

import (
	"errors"
	"fmt"
)

func longeststring(arr []string) (string,error){
	defer func ()  {
		if r:=recover(); r!=nil  {
			fmt.Println("error occured")
		}
	}()
if len(arr)>10 {
	return "",errors.New("array is too long")
}
str:=arr[0]
for _, v := range arr {
	if len(str)<len(v) {
		str=v
	}
}
return str,nil
}
func main() {
	
	fruits := []string{"banana","apple","jackfruit","orange","pineApple"}
	r,err:=longeststring(fruits)
	if err!=nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r)
	
}