package main
//
//import (
//	"crypto/md5"
//	"encoding/json"
//	"fmt"
//	"io"
//	"io/ioutil"
//	"net/http"
//)
//
//var uploadForm = []byte(`
//<html>
//<body>
//    <form action="/upload" method="post" enctype="multipart/form-data">
//        Image: <input type="file" name="my_file">
//        <input type="submit" value="Upload">
//    </form>
//</body>
//</html>
//`)
//
//func mainpage(w http.ResponseWriter, r *http.Request) {
//	w.Write(uploadForm)
//}
//
//func uploadPage(w http.ResponseWriter, r *http.Request) {
//	r.ParseMultipartForm(5 * 1025 * 1025)
//	file, handler, err := r.FormFile("my_file")
//	if err != nil {
//		fmt.Print(err)
//		return
//	}
//	defer file.Close()
//	fmt.Fprintf(w, "handler filename %v\n", handler)
//	fmt.Fprintf(w, "hendler header %v\n", handler.Header)
//	hasher := md5.New()
//	io.Copy(hasher, file)
//	fmt.Fprintf(w, "md5 %x\n", hasher.Sum(nil))
//}
//
//var parse struct {
//	id   int
//	user string
//}
//
///*
//	curl -v -X POST \
//	  -H "Content-Type: application/json" \
//	  -d '{"id": 2, "user": "evasily"}' \
//	  http://localhost:8080/raw_body
//*/
//
//func uploadbody(w http.ResponseWriter, r *http.Request) {
//	body, _ := ioutil.ReadAll(r.Body)
//	defer r.Body.Close()
//
//	p := &parse{}
//	err := json.Unmarshal(boday, p)
//	if err != nil {
//		panic(err)
//	}
//
//	fmt.Fprintf(w, "content-type %v\n",
//		r.Header.Get("Content-Type"))
//	fmt.Fprintf(w, "parse %v\n", p)
//}
//func main() {
//	mux := http.NewServeMux()
//	mux.HandleFunc("/", mainpage)
//	mux.HandleFunc("/", uploadPage)
//	if err := http.ListenAndServe(":8080", mux); err != nil {
//		panic(err)
//	}
//}
