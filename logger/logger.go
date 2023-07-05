package logger

import "github.com/AfterShip/gopkg/log"

var _logger *log.Logger

func Init(loglevel string) error {
	var err error
	_logger, err = log.NewLogger(loglevel, "json", log.DefaultSamplingConfig())
	return err
}

func Get() *log.Logger {
	if _logger != nil {
		return _logger
	}
	return log.GlobalLogger()
}
