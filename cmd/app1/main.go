package main
package main

import (
	"github.com/sirupsen/logrus"
	"example.com/multi-main/pkg/hello"
)

func main() {
	logrus.WithField("app", "app1").Info(hello.String())
}
