package MyLogger

type LoggerI interface {
	PrintInfo(message string, properties map[string]string) (int, error)
	PrintError(message string, properties map[string]string) (int, error)
	PrintFatal(message string, properties map[string]string)
}