;; Adversarial 1: a counter in a global. The output is a real invoice whose number is INV-<count>,
;; so a reused instance shows up as a changed number. Generated from the invoice sample in sandbox_test.go.
(module
  (memory (export "memory") 1)
  (global $n (mut i32) (i32.const 0))
  (data (i32.const 4096) "{\22source\22:{\22system\22:\22test\22,\22id\22:\22inv-1\22},\22number\22:\22INV-0\22,\22status\22:\22open\22,\22issue_date\22:\222026-12-01\22,\22due_date\22:null,\22currency\22:\22USD\22,\22customer\22:{\22system\22:\22test\22,\22id\22:\22cus-1\22,\22name\22:\22Acme\22},\22lines\22:[],\22subtotal_minor\22:0,\22tax_minor\22:0,\22total_minor\22:0,\22amount_paid_minor\22:0,\22amount_due_minor\22:0}")
  (func (export "alloc") (param i32) (result i32) (i32.const 1024))
  (func (export "invoke") (param i32) (param i32) (result i64)
    (global.set $n (i32.add (global.get $n) (i32.const 1)))
    (i32.store8 (i32.const 4151) (i32.add (i32.const 48) (global.get $n)))
    (i64.or (i64.shl (i64.const 4096) (i64.const 32)) (i64.const 292))))
