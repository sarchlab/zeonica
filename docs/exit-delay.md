# Exit Delay

A program ends some cycles after its first valid `RETURN`. The simulator does not
wait for operations that are still in flight on other tiles: whatever has not
been stored when the program stops is lost.

By default `RETURN_VALUE` stops at once and `RETURN_VOID` keeps running for 100
cycles. `exit_delay` in the architecture spec replaces both:

```yaml
simulator:
  exit_delay: 1000   # cycles to keep running after RETURN
```

With `exit_delay` set, later `RETURN`s during the delay are ignored.

## When To Raise It

A mapping is compiled for given operation latencies. When a latency is raised
afterwards (`ZEONICA_OPERATION_LATENCY_FILE`), loop control and `RETURN` may run
on time while the slower operations fall behind. The last stores are then
dropped, and `totalCycles` still looks unchanged because it follows the `RETURN`.

## Finding The Finish Time

`totalCycles` includes the exit delay, so do not use it to compare runs with a
raised delay. The report has two fields for that, both 0-based cycle numbers:

- `returnCycle`: the first valid `RETURN`.
- `lastStoreCycle`: the issue of the last valid `STORE`, `STD` or `ST`. Vector
  stores are not counted, and a shared-memory store completes later than this.

The later of the two is the finish time, provided that

- the output check passed,
- raising `exit_delay` further does not change `lastStoreCycle`, and
- the program does not store past its end. Some mappings, such as `bicg`, keep
  issuing valid stores after the `RETURN`. This is why the simulator cannot simply
  wait for the last store.
