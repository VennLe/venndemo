package log

import (
	"io"
	stlog "log"
	"net/http"
	"os"
)

var log *stlog.Logger

// 自定义日志log类型，一个包装的string类型
// 之所以包装string类型，是因为这样才可以将它作为接收器，去实现接口Writer的方法
type fileLog string

// 实现Writer接口的Write方法,write方法是用来写入各种数据的，但一般只是注重写的过程，以及写入的目标
func (fl fileLog) Write(data []byte) (int, error) {
	// os.OpenFile()打开指定目录的文件，如果不存在就创建出来
	file, err := os.OpenFile(string(fl), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	// 方法结束之前记得将文件对象要关闭
	defer file.Close()
	if err != nil {
		return 0, err
	}
	return file.Write(data)
}

func Run(destination string) {
	log = stlog.New(fileLog(destination), "Go ", stlog.LstdFlags)
}

func RegisterHandlers() {
	http.HandleFunc("/log", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			msg, err := io.ReadAll(r.Body)
			if err != nil || len(msg) == 0 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			write(string(msg))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
	})
}

func write(message string) {
	log.Printf("%v\n", message)
}
