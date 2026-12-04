;; Adversarial 3: an infinite loop. Only the deadline can stop it.
(module
  (memory (export "memory") 1)
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64)
    (loop $spin (br $spin))
    (i64.const 0)))
