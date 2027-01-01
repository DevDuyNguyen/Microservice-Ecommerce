package MyLogger

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"runtime/debug"
	"sync"
	"time"
)

type Level int8

const (
	LevelInfo Level = iota
	LevelError
	LevelFatal
)

func (l Level) String() string {
	switch l {
	case LevelInfo:
		return "Info"
	case LevelError:
		return "Error"
	case LevelFatal:
		return "Fatal"
	default:
		return "" //"" denotes that level isn't supported
	}
}

type Log struct {
	Level      string            `json:"level"`
	Time       string            `json:"time"`
	Message    string            `json:"message"`
	Properties map[string]string `json:"properties"`
	Trace      string            `json:"trace"`
}

//implement interface LoggerI
type Logger struct {
	out              io.Writer
	minSeverityLevel Level
	mutex            sync.Mutex
}

var cachedLogger *Logger

func New(out io.Writer, minSeverityLevel Level) (*Logger, error) {
	if cachedLogger == nil {
		if out==nil{
			log.Panicf("io writer is not provided")
		}	
		cachedLogger = &Logger{
			out:              out,
			minSeverityLevel: minSeverityLevel,
		}
	}
	return cachedLogger, nil
}

func (l *Logger) print(level Level, message string, properties map[string]string) (int, error){
	//only record logs with severity level >= min severity level
	if level<l.minSeverityLevel{
		return 0,nil
	}

	tmpLog:=Log{
		Level: level.String(),
		Time: time.Now().UTC().Format(time.RFC3339),
		Message: message,
		Properties: properties,
	}

	//add the stack trace to debug easier
	if level>=LevelError{
		tmpLog.Trace=string(debug.Stack())
	}

	var logLine []byte
	logLine,err:=json.Marshal(tmpLog)
	if err!=nil{
		logLine=[]byte("Unable to create json for log level "+tmpLog.Level+" with message: "+message)
	}
	logLine = append(logLine, '\n')

	//avoid race condition
	l.mutex.Lock()
	defer l.mutex.Unlock()

	return l.out.Write(logLine)

}

func (l *Logger) PrintInfo(message string, properties map[string]string) (int,error){
	return l.print(LevelInfo, message, properties)
}
func (l *Logger) PrintError(message string, properties map[string]string) (int,error){
	return l.print(LevelError, message, properties)
}
func (l *Logger) PrintFatal(message string, properties map[string]string){
	l.print(LevelFatal, message, properties)
	os.Exit(1)
}

