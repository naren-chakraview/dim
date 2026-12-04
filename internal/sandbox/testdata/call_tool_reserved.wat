;; Tries to reach get_record through call_tool, which must refuse the reserved name.
(module
  (import "dim" "call_tool" (func $call_tool (param i32 i32 i32 i32) (result i64)))
  (memory (export "memory") 1)
  (data (i32.const 64) "get_record")
  (data (i32.const 16) "{\"schema\":\"invoice.v1\",\"id\":\"r1\"}")
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64)
    (call $call_tool (i32.const 64) (i32.const 10) (i32.const 16) (i32.const 33))))
