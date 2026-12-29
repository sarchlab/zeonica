# Compiled II: 5

PE(0,0):
{
  GRANT_ONCE, [#0] -> [NORTH, RED] (t=3, inv_iters=0)
} (idx_per_ii=3)

PE(0,1):
{
  GRANT_PREDICATE, [NORTH, RED], [X2Y0, RED] -> [$0] (t=7, inv_iters=1)
} (idx_per_ii=2)
{
  PHI_START, [SOUTH, RED], [$0] -> [NORTH, RED] (t=4, inv_iters=0)
} (idx_per_ii=4)

PE(2,1):
{
  DATA_MOV, [NORTH, RED] -> [X-2Y0, RED] (t=6, inv_iters=1)
} (idx_per_ii=1)

PE(3,1):
{
  GRANT_PREDICATE, [$0], [NORTH, RED] -> [NORTH, RED] (t=5, inv_iters=1)
} (idx_per_ii=0)
{
  DATA_MOV, [NORTH, RED] -> [$0] (t=3, inv_iters=0)
} (idx_per_ii=3)

PE(0,2):
{
  DATA_MOV, [SOUTH, RED] -> [$0] (t=5, inv_iters=1)
  DATA_MOV, [X2Y0, RED] -> [$8] (t=5, inv_iters=1)
} (idx_per_ii=0)
{
  ADD, [NORTH, RED], [$0] -> [SOUTH, RED], [$0] (t=6, inv_iters=1)
} (idx_per_ii=1)
{
  GRANT_PREDICATE, [$0], [$8] -> [EAST, RED] (t=7, inv_iters=1)
} (idx_per_ii=2)
{
  LOAD, [X2Y0, RED] -> [NORTH, RED] (t=3, inv_iters=0)
} (idx_per_ii=3)

PE(1,2):
{
  RETURN_VALUE, [WEST, RED] (t=8, inv_iters=1)
} (idx_per_ii=3)

PE(2,2):
{
  DATA_MOV, [EAST, RED] -> [SOUTH, RED] (t=5, inv_iters=1)
} (idx_per_ii=0)
{
  GEP, [arg2], [EAST, RED] -> [X-2Y0, RED] (t=2, inv_iters=0)
} (idx_per_ii=2)
{
  DATA_MOV, [EAST, RED] -> [X-2Y0, RED] (t=4, inv_iters=0)
} (idx_per_ii=4)

PE(3,2):
{
  GRANT_ONCE, [#0] -> [$0] (t=0, inv_iters=0)
} (idx_per_ii=0)
{
  PHI_START, [$0], [SOUTH, RED] -> [NORTH, RED], [WEST, RED], [$0] (t=1, inv_iters=0)
} (idx_per_ii=1)
{
  ADD, [$0], [#1] -> [$0], [SOUTH, RED] (t=2, inv_iters=0)
} (idx_per_ii=2)
{
  ICMP_EQ, [$0], [#32] -> [$0], [WEST, RED] (t=3, inv_iters=0)
} (idx_per_ii=3)
{
  NOT, [$0] -> [SOUTH, RED], [WEST, RED] (t=4, inv_iters=0)
} (idx_per_ii=4)

PE(0,3):
{
  MUL, [$0], [$8] -> [SOUTH, RED] (t=5, inv_iters=1)
} (idx_per_ii=0)
{
  LOAD, [X2Y0, RED] -> [$8] (t=4, inv_iters=0)
  DATA_MOV, [SOUTH, RED] -> [$0] (t=4, inv_iters=0)
} (idx_per_ii=4)

PE(2,3):
{
  DATA_MOV, [EAST, RED] -> [X-2Y0, RED] (t=3, inv_iters=0)
} (idx_per_ii=3)

PE(3,3):
{
  GEP, [arg0], [SOUTH, RED] -> [WEST, RED] (t=2, inv_iters=0)
} (idx_per_ii=2)

