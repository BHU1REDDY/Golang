package main

import "fmt"

func main() {
	languages := make(map[string]string) // map[key]value

	languages["JS"] = "javascript"
	languages["PY"] = "python"
	languages["RB"] = "Ruby"

	fmt.Println(languages) // map[JS:javascript PY:python RB:Ruby]
	fmt.Println(languages["JS"]) // javascript
	delete(languages,"JS") // delete(name_of_the_map,key)
	fmt.Println(languages) // map[PY:python RB:Ruby]

	for key,value := range languages{
		fmt.Printf("For key %v, value is %v\n",key,value)
	}
	//For key PY, value is python
    //For key RB, value is Ruby
}