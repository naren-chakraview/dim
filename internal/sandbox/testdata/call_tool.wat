;; Calls the host's call_tool("lookup", "{}") and returns what the host returns.
(module
  (import "dim" "call_tool" (func $call_tool (param i32 i32 i32 i32) (result i64)))
  (memory (export "memory") 1)
  (data (i32.const 64) "lookup")
  (data (i32.const 16) "{}")
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64)
    (call $call_tool (i32.const 64) (i32.const 6) (i32.const 16) (i32.const 2))))
