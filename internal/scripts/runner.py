import contextlib
import json
import sys

sys.stderr.reconfigure(encoding="utf-8", errors="backslashreplace")
source = sys.stdin.buffer.read().decode("utf-8")
scope = {"__name__": "chromiumalpha_script"}
with contextlib.redirect_stdout(sys.stderr):
    exec(compile(source, "<脚本>", "exec"), scope)
    main = scope.get("main")
    if not callable(main):
        raise ValueError("请定义 def main():")
    result = main()
    if result is None:
        raise ValueError("请在 main() 中使用 return 返回内容")
    text = str(result)

sys.stdout.buffer.write(json.dumps(text, ensure_ascii=False).encode("utf-8"))
