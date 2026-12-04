;; Adversarial 2: imports a clock the host never provided. Must not instantiate.
(module
  (import "env" "now" (func (result i64)))
  (memory (export "memory") 1)
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64) (i64.const 0)))
