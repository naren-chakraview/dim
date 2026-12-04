;; Calls the host's get_record({"schema":"invoice.v1","id":"r1"}) and returns the host's result.
(module
  (import "dim" "get_record" (func $get_record (param i32 i32) (result i64)))
  (memory (export "memory") 1)
  (data (i32.const 16) "{\"schema\":\"invoice.v1\",\"id\":\"r1\"}")
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64)
    (call $get_record (i32.const 16) (i32.const 33))))
