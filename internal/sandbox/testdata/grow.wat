;; Adversarial 4: a memory bomb. It grows one page at a time and traps when growth is refused,
;; which happens at the instance memory cap.
(module
  (memory (export "memory") 1)
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64)
    (loop $grow
      (if (i32.eq (memory.grow (i32.const 1)) (i32.const -1))
        (then unreachable))
      (br $grow))
    (i64.const 0)))
