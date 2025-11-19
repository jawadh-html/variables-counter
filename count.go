package main 

import "fmt"

func main(){
    
    var input string
    fmt.Print("Enter a sentence to count its characteristics: ")
    fmt.Scan(&input)
    
    count:=0
    
    for i :=0; i <len(input) ;i++ {
        count++
    }
    
    fmt.Printf("The %s has %d characteristics ! ", input , count)
    
    
    
}