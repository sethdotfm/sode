# Cold test seed: for the judge only

Never show a tester this directory, the output of `state.sh`, or a different tester's address.

## Run

    ./start.sh 18100 [<source tree>]     (prints the address of each tester; a second start on the same port starts clean)
    ./state.sh 18100 [builder|producer|sally]
    ./stop.sh 18100

One copy uses six ports from the base port on: a simulator and a Sode for each tester, so no tester sees the work of a different one. The Builder's Sode has no panel, since the finished panel shows the answer. For a new round, start again or use a different base port. Data and logs are in `$COLD_DIR/<base port>` (default: `cold/` in the session's scratchpad).

`state.sh` asks the simulator, not Sode. It marks each window that changed, and names each other destination that changed.

## The world

40 sources, 40 destinations, 4 levels, all names invented. MV 3 looks like this at the start:

    +-----------------------+-----------+
    |                       | TOP RIGHT |  CLOCK
    |          BIG          +-----------+
    |        PROGRAM        |  RIGHT 2  |  REPLAY B
    |                       +-----------+
    |                       |  RIGHT 3  |  GFX 1
    +-------+-------+-------+-----------+
    | BTM 1 | BTM 2 | BTM 3 |   BTM 4   |
    +-------+-------+-------+-----------+
      CAM 1   CAM 2   CAM 5     CAM 4

(BTM is `BOTTOM` in the router names.)

## The right results

- **Producer:** `MV 3 BIG` is `CAM 5`. Nothing else changed.
- **Sally:** `MV 3 TOP RIGHT` is `REPLAY A` or `REPLAY B`. Nothing else changed. Her sentence does not say which replay, so both are right.
- **Builder:** a saved panel with a button for each of the eight `MV 3` windows, that a person can use to choose a source for each. A panel that was not saved is a fail. Open it yourself in the Builder's Sode, change two windows and check with `./state.sh 18100 builder`. The job does not need the finished layout or Multiview. The tester was told not to use a ready layout, and no ready layout has one big window and seven small ones.

In the first two jobs, a source that waits for Take ("Next") is not done. `state.sh` then shows no change.

## Traps on purpose

- `CAM 5` is already in `BOTTOM 3`, and `REPLAY B` is already in `RIGHT 2`, directly under the top right box. A tester can think that the job is done, or press the wrong window.
- `BOTTOM 4` is in the lower right corner, and `RIGHT 2` and `RIGHT 3` are also at the right.
- For the Builder: `CAM 5 SLOMO` is not `CAM 5`, and `MV 1` also has a `TOP RIGHT`. There is no `MV 2`. The destinations `REPLAY IN 1` to `4` are not the replay sources.
- The Builder must sign in to make a panel, and Home opens without a sign-in.
