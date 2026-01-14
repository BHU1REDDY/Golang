package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"` // alias for Name if we dont want first letter to be capital
	Price    int
	Platform string
	Password string `json:"-"` // "-" will hide this field
	Tags     []string `json:"tags,omitempty"` // omit field if its empty or zero
}

func main() {
	// EncodeJson()
	Decodejson()
}

func EncodeJson() {
	lcoCourses := []course{
		{"react", 299, "learnCodeOnline.in", "test@123", []string{"webdev", "js"}},
		{"react", 299, "learnCodeOnline.in", "test@123", []string{"webdev", "js"}},
		{"react", 299, "learnCodeOnline.in", "test@123", []string{"webdev", "js"}},
	}
	fmt.Println(lcoCourses)
	//finalJson,err:= json.Marshal(lcoCourses) // Marshal(slice) 
	//or
	finalJson,err := json.MarshalIndent(lcoCourses,"","\t")
	if err!=nil{
		panic(err)
	}	 
	fmt.Printf("%s\n",finalJson)
	//** %s converts bytes to characters 
}

func Decodejson(){
	jsonDataFromWeb := []byte(`
	{  
	   "coursename":"react",
	   "Price":299,
	   "Platform":"learnCodeOnline.in",
	   "tags":["web-dev","js"]
	}
	`)

	var lcoCourse course 

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid{
		fmt.Println("json is valid")
		json.Unmarshal(jsonDataFromWeb,&lcoCourse)
		fmt.Printf("%#v\n",lcoCourse)
	}else{
		fmt.Println("json is not valid")
	}

	//converts json into a map
	var myOnlineData map[string]interface{} // interface{} (can store any type — string, int, array, bool, nested map, etc.)
	json.Unmarshal(jsonDataFromWeb,&myOnlineData)
	fmt.Printf("%#v\n",myOnlineData)

	for key,value := range myOnlineData{
		fmt.Printf("key is %v and value is %v\n",key,value)
	}
}