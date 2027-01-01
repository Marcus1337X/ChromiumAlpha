import ast
import contextlib
import io
import json
import sys


class Output(io.StringIO):
    def write(self, text):
        if self.tell() + len(text) > 4 << 20:
            raise ValueError("打印内容超过上限")
        return super().write(text)


def run(source):
    scope = {"__name__": "__main__"}
    tree = ast.parse(source, "<脚本>")
    # Capture the last expression in place. Never evaluate it a second time.
    if tree.body and isinstance(tree.body[-1], ast.Expr):
        last = tree.body[-1]
        target = ast.copy_location(ast.Name("__ca_last__", ast.Store()), last)
        tree.body[-1] = ast.copy_location(ast.Assign([target], last.value), last)
    code = compile(tree, "<脚本>", "exec")

    # Observe actual calls, including aliases and the usual __main__ guard.
    # A main() that returned None still ran and must not be called again.
    called = None
    returned = None

    def observe(frame, event, value):
        nonlocal called, returned
        if event == "return":
            main = scope.get("main")
            if frame.f_code is getattr(main, "__code__", None):
                called, returned = main, value

    if "main" in code.co_names:
        sys.setprofile(observe)
    try:
        exec(code, scope)
    finally:
        sys.setprofile(None)

    main = scope.get("main")
    if main is not called and callable(main) and getattr(main, "__module__", None) == "__main__":
        from inspect import signature
        try:
            signature(main).bind()
        except TypeError:
            pass  # A parameterized helper needs an explicit call.
        else:
            returned = main()
    for value in (returned, scope.get("result"), scope.get("__ca_last__")):
        if value is not None:
            return str(value)


sys.stderr.reconfigure(encoding="utf-8", errors="backslashreplace")
output = Output()
try:
    with contextlib.redirect_stdout(output):
        text = run(sys.stdin.buffer.read().decode("utf-8"))
except BaseException:
    sys.stderr.write(output.getvalue())
    raise

if text is not None:
    sys.stderr.write(output.getvalue())
elif output.tell():
    text = output.getvalue().removesuffix("\n")
else:
    raise ValueError("脚本没有输出，请使用 return、result、末行表达式或 print()")

sys.stdout.buffer.write(json.dumps(text, ensure_ascii=False).encode("utf-8"))
