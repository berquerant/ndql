# lua(script: String, entrypoint: String) -> []Node

This is one of the available generators (requires `--allow exec`, `--allow func:lua`, or `--unsafe`).
It generates nodes by executing Lua scripts.

The entrypoint must specify a function predefined within the script.
This function must accept exactly one argument and return a string.
The first argument is the current node, passed as a Lua table.
A global table `E` is predefined, exposing `E.get(name)` and `E.get(name, default)` to read environment variables (returning `""` or `default` when unset or empty).

For example, the following expression calculates the logarithm of the size attribute and stores the result in the lsize attribute:

```
lua("function f(n) return \"lsize=\" .. tostring(math.log(n.size, 10)) end", "f")
```

If `@file` is specified as script, the contents of the file will be used (requires `--allow fs` or `--unsafe`).
