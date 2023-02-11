package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/gookit/color"
)

func GetTime() string {
	return time.Now().Format("15:04:05")
}

func LogError(format string, content ...any) {
	color.Printf("<fg=white>[</><fg=magenta;op=bold>%s</><fg=white>] </><fg=red;op=bold>ERROR   </><fg=white>| </><fg=blue>%s</><fg=white></>\n", GetTime(), fmt.Sprintf(format, content...))
}

func LogSuccess(format string, content ...any) {
	color.Printf("<fg=white>[</><fg=magenta;op=bold>%s</><fg=white>] </><fg=green;op=bold>SUCCESS </><fg=white>| </><fg=blue>%s</><fg=white></>\n", GetTime(), fmt.Sprintf(format, content...))
}

func LogInfo(format string, content ...any) {
	color.Printf("<fg=white>[</><fg=magenta;op=bold>%s</><fg=white>] </><fg=yellow;op=bold>INFO    </><fg=white>| </><fg=blue>%s</><fg=white></>\n", GetTime(), fmt.Sprintf(format, content...))
}

func LogInput(format string, content ...any) string {
	var Object string
	color.Printf("<fg=white>[</><fg=magenta;op=bold>INPUT</><fg=white>] </><fg=blue>%s: </><fg=white></>", fmt.Sprintf(format, content...))
	fmt.Scanln(&Object)

	return Object
}

func LogPanic(format string, content ...any) {
	color.Printf("<fg=white>[</><fg=magenta;op=bold>%s</><fg=white>] </><fg=red;op=bold>PANIC   </><fg=white>| </><fg=blue>%s</><fg=white></>\n", GetTime(), fmt.Sprintf(format, content...))
	time.Sleep(1 * time.Second)
	os.Exit(0)
}
