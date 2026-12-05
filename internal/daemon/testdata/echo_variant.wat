;; The sandbox echo fixture with a different heap start: a distinct module, same behaviour.
;; Echo: returns its input unchanged. Exercises the ABI: alloc, memory, invoke.
(module
  (memory (export "memory") 2)
  (global $heap (mut i32) (i32.const 2048))
  (func (export "alloc") (param $size i32) (result i32)
    (local $p i32)
    (local.set $p (global.get $heap))
    (global.set $heap (i32.add (global.get $heap) (local.get $size)))
    (local.get $p))
  (func (export "invoke") (param $ptr i32) (param $len i32) (result i64)
    (i64.or
      (i64.shl (i64.extend_i32_u (local.get $ptr)) (i64.const 32))
      (i64.extend_i32_u (local.get $len)))))
