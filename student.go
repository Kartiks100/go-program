package main
import "fmt"
type student struct{
	name string
	ptage float64
	grade string 
	/*display marks() method has student as the receiver type*/
	func (e student) displaymarks(){
		fmt.printf("marks of %f %% and grade is %s,e.name,e.ptage,e.grade")
	}
	func main(){
		stud1:student{
			name:"riya prakash",
			ptage:85.70,
			grade:"A+",
			
		}
		stud1.displaymarks()
	}
}