// Author: Lutong.li
package tapm

import (
	"context"

	"github.com/sirupsen/logrus"
)

type Log struct{}

var Logger = &Log{}

func init() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
}

func (log *Log) Info(ctx context.Context, action string, data map[string]interface{}) {
	data["action"] = action
	logrus.WithFields(data).Info()
}

func (log *Log) Warn(ctx context.Context, action string, data map[string]interface{}) {
	data["action"] = action
	logrus.WithFields(data).Warn()
}
func (log *Log) Debug(ctx context.Context, action string, data map[string]interface{}) {
	data["action"] = action
	logrus.WithFields(data).Debug()
}
func (log *Log) Error(ctx context.Context, action string, data map[string]interface{}, err error) {
	data["action"] = action
	logrus.WithFields(data).WithError(err).Error()
}
