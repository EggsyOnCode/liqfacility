# Golden scenario changes for review (D-95 restore-to-target sizing)

Generated from `git diff 79b5755^ 79b5755` (commit "golden: regenerate for D-95"). The goldens have not changed since (`git log a3fb524..stage6/coverage -- testdata/scenarios/*.golden.json` lists only 79b5755). Per scenario: requests (requested and filled quantity, final state), fills (source, quantity, price), and event-count changes. Raw diff: `git diff 79b5755^ 79b5755 -- testdata/scenarios/`.

## 02_moderate_shock

Requests (before -> after):

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| s1 | pos-1 | filled | 30.000000000000000000 -> 11.857707509881422925 | 30.000000000000000000 -> 11.857707509881422925 | 0.000000 |
| s2 | pos-2 | filled | 30.000000000000000000 -> 11.857707509881422925 | 30.000000000000000000 -> 11.857707509881422925 | 0.000000 |
| s3 | pos-3 | filled | 30.000000000000000000 -> 11.857707509881422925 | 30.000000000000000000 -> 11.857707509881422925 | 0.000000 |

Fills (before | after):

| before | after |
| --- | --- |
| s1 commitment 30.000000000000000000 @ 89.240000 | s1 commitment 11.857707509881422925 @ 89.240000 |
| s2 commitment 30.000000000000000000 @ 89.240000 | s2 commitment 11.857707509881422925 @ 89.240000 |
| s3 commitment 30.000000000000000000 @ 89.240000 | s3 commitment 11.857707509881422925 @ 89.240000 |

Event counts changed: ReservationReleased 0 -> 3

## 03_severe_shock

Requests (before -> after):

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| s1 | pos-1 | filled | 60.000000000000000000 -> 24.074074074074074075 | 60.000000000000000000 -> 24.074074074074074075 | 0.000000 |
| s2 | pos-2 | filled | 60.000000000000000000 -> 24.074074074074074075 | 60.000000000000000000 -> 24.074074074074074075 | 0.000000 |
| s3 | pos-3 | filled | 60.000000000000000000 -> 26.000000000000000000 | 60.000000000000000000 -> 26.000000000000000000 | 0.000000 |
| s4 | pos-4 | filled | 20.000000000000000000 -> 26.000000000000000000 | 20.000000000000000000 -> 26.000000000000000000 | 0.000000 |
| s4/c1 | pos-4 -> - | auctioned -> - | 40.000000000000000000 -> - | 40.000000000000000000 -> - | 0.000000 -> - |
| s5 | pos-5 | auctioned -> filled | 60.000000000000000000 -> 26.000000000000000000 | 60.000000000000000000 -> 26.000000000000000000 | 0.000000 |

Fills (before | after):

| before | after |
| --- | --- |
| s1 commitment 60.000000000000000000 @ 77.600000 | s1 commitment 24.074074074074074075 @ 77.600000 |
| s2 commitment 40.000000000000000000 @ 77.600000 | s2 commitment 24.074074074074074075 @ 77.600000 |
| s2 commitment 20.000000000000000000 @ 76.000000 | s3 commitment 26.000000000000000000 @ 77.600000 |
| s3 commitment 60.000000000000000000 @ 76.000000 | s4 commitment 25.851851851851851850 @ 77.600000 |
| s4 commitment 20.000000000000000000 @ 76.000000 | s4 commitment 0.148148148148148150 @ 76.000000 |
| s4/c1 auction 40.000000000000000000 @ 75.000000 | s5 commitment 26.000000000000000000 @ 76.000000 |
| s5 auction 60.000000000000000000 @ 75.000000 |  |

Event counts changed: AuctionCleared 1 -> 0; AuctionOpened 1 -> 0; BidPlaced 1 -> 0; CapacityExhausted 1 -> 0; CapacityReserved 4 -> 5; CommitmentExhausted 2 -> 1; CommitmentExpired 1 -> 2; EscrowLocked 4 -> 3; EscrowUnlocked 4 -> 3; LiquidationAuctioned 2 -> 0; LiquidationEnteredAuction 2 -> 0; LiquidationFilled 4 -> 5; LiquidationQueued 2 -> 0; LiquidationSettling 6 -> 5; LiquidationSplit 1 -> 0; ReservationConsumed 5 -> 6; ReservationReleased 0 -> 6

Queue sizes: [0, 0, 2, 0] -> [0, 0]

## 04_thin_auction

Requests (before -> after):

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| s1 | pos-1 | filled | 60.000000000000000000 -> 24.074074074074074075 | 60.000000000000000000 -> 24.074074074074074075 | 0.000000 |
| s2 | pos-2 | filled | 60.000000000000000000 -> 24.074074074074074075 | 60.000000000000000000 -> 24.074074074074074075 | 0.000000 |
| s3 | pos-3 | filled | 60.000000000000000000 -> 26.000000000000000000 | 60.000000000000000000 -> 26.000000000000000000 | 0.000000 |
| s4 | pos-4 | filled | 20.000000000000000000 -> 26.000000000000000000 | 20.000000000000000000 -> 26.000000000000000000 | 0.000000 |
| s4/c1 | pos-4 -> - | auctioned -> - | 40.000000000000000000 -> - | 40.000000000000000000 -> - | 0.000000 -> - |
| s5 | pos-5 | auctioned -> filled | 40.000000000000000000 -> 26.000000000000000000 | 40.000000000000000000 -> 26.000000000000000000 | 0.000000 |
| s5/c1 | pos-5 -> - | returned_to_venue -> - | 20.000000000000000000 -> - | 0.000000000000000000 -> - | 0.000000 -> - |

Fills (before | after):

| before | after |
| --- | --- |
| s1 commitment 60.000000000000000000 @ 77.600000 | s1 commitment 24.074074074074074075 @ 77.600000 |
| s2 commitment 40.000000000000000000 @ 77.600000 | s2 commitment 24.074074074074074075 @ 77.600000 |
| s2 commitment 20.000000000000000000 @ 76.000000 | s3 commitment 26.000000000000000000 @ 77.600000 |
| s3 commitment 60.000000000000000000 @ 76.000000 | s4 commitment 25.851851851851851850 @ 77.600000 |
| s4 commitment 20.000000000000000000 @ 76.000000 | s4 commitment 0.148148148148148150 @ 76.000000 |
| s4/c1 auction 40.000000000000000000 @ 75.000000 | s5 commitment 26.000000000000000000 @ 76.000000 |
| s5 auction 40.000000000000000000 @ 75.000000 |  |

Event counts changed: AuctionCleared 2 -> 0; AuctionOpened 2 -> 0; BidPlaced 2 -> 0; CapacityExhausted 1 -> 0; CapacityReserved 4 -> 5; CommitmentExhausted 2 -> 1; CommitmentExpired 0 -> 1; EscrowLocked 4 -> 2; EscrowUnlocked 4 -> 2; LiquidationAuctioned 2 -> 0; LiquidationEnteredAuction 3 -> 0; LiquidationFilled 4 -> 5; LiquidationQueued 4 -> 0; LiquidationReturnedToVenue 1 -> 0; LiquidationSettling 6 -> 5; LiquidationSplit 2 -> 0; ReservationConsumed 5 -> 6; ReservationReleased 0 -> 6

Queue sizes: [0, 2, 1, 0] -> [0]

## 05_cures

Requests (before -> after):

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| s1 | pos-1 | filled | 50.000000000000000000 -> 22.727272727272727273 | 50.000000000000000000 -> 22.727272727272727273 | 0.000000 |
| s2 | pos-2 | auctioned -> filled | 30.000000000000000000 -> 22.727272727272727273 | 30.000000000000000000 -> 22.727272727272727273 | 0.000000 |
| s2/c1 | - -> pos-2 | - -> filled | - -> 2.727272727272727273 | - -> 2.727272727272727273 | - -> 0.000000 |
| s3 | pos-3 | cured -> filled | 30.000000000000000000 -> 1.818181818181818181 | 0.000000000000000000 -> 1.818181818181818181 | 0.000000 |
| s3/c1 | - -> pos-3 | - -> auctioned | - -> 28.181818181818181819 | - -> 28.181818181818181819 | - -> 0.000000 |
| s4 | pos-4 | cured | 30.000000000000000000 | 0.000000000000000000 | 0.000000 |
| s5 | pos-5 | auctioned | 30.000000000000000000 | 30.000000000000000000 | 0.000000 |

Fills (before | after):

| before | after |
| --- | --- |
| s1 commitment 50.000000000000000000 @ 87.300000 | s1 commitment 22.727272727272727273 @ 87.300000 |
| s2 auction 30.000000000000000000 @ 80.000000 | s2 commitment 22.727272727272727273 @ 87.300000 |
| s5 auction 30.000000000000000000 @ 80.000000 | s2/c1 commitment 2.727272727272727273 @ 87.300000 |
|  | s3 commitment 1.818181818181818181 @ 87.300000 |
|  | s3/c1 auction 28.181818181818181819 @ 80.000000 |
|  | s5 auction 30.000000000000000000 @ 80.000000 |

Event counts changed: CapacityExhausted 1 -> 2; CapacityReserved 1 -> 4; LiquidationCured 2 -> 1; LiquidationFilled 1 -> 4; LiquidationSettling 3 -> 6; LiquidationSplit 0 -> 2; ReservationConsumed 1 -> 4; ReservationReleased 0 -> 2

Queue sizes: [0, 4, 3, 2, 0] -> [0, 3, 2, 0]

## 06_trading_halt

Requests (before -> after):

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| h1 | pos-1 | filled | 30.000000000000000000 -> 27.892561983471074381 | 30.000000000000000000 -> 27.892561983471074381 | 0.000000 |
| h2 | pos-2 | filled | 20.000000000000000000 -> 22.107438016528925619 | 20.000000000000000000 -> 22.107438016528925619 | 0.000000 |
| h2/c1 | pos-2 | auctioned | 10.000000000000000000 -> 5.894736846889952151 | 10.000000000000000000 -> 5.894736846889952151 | 0.000000 |
| h3 | pos-3 | returned_to_venue -> auctioned | 25.000000000000000000 -> 2.107438016528925619 | 0.000000000000000000 -> 2.107438016528925619 | 0.000000 |
| h3/c1 | - -> pos-3 | - -> returned_to_venue | - -> 22.892561983471074381 | - -> 0.000000000000000000 | - -> 0.000000 |

Fills (before | after):

| before | after |
| --- | --- |
| h1 commitment 30.000000000000000000 @ 85.360000 | h1 commitment 27.892561983471074381 @ 85.360000 |
| h2 commitment 20.000000000000000000 @ 85.360000 | h2 commitment 22.107438016528925619 @ 85.360000 |
| h2/c1 auction 10.000000000000000000 @ 85.000000 | h2/c1 auction 5.894736846889952151 @ 85.000000 |
|  | h3 auction 2.107438016528925619 @ 85.000000 |

Event counts changed: LiquidationAuctioned 1 -> 2; LiquidationSettling 3 -> 4; LiquidationSplit 1 -> 2; ReservationReleased 0 -> 1

## 07_stale_price

Requests (before -> after):

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| s1 | pos-1 | filled | 30.000000000000000000 -> 27.892561983471074381 | 30.000000000000000000 -> 27.892561983471074381 | 0.000000 |
| s2 | pos-2 | filled | 30.000000000000000000 -> 27.892561983471074381 | 30.000000000000000000 -> 27.892561983471074381 | 0.000000 |

Fills (before | after):

| before | after |
| --- | --- |
| s1 commitment 30.000000000000000000 @ 85.360000 | s1 commitment 27.892561983471074381 @ 85.360000 |
| s2 commitment 30.000000000000000000 @ 85.360000 | s2 commitment 27.892561983471074381 @ 85.360000 |

Event counts changed: ReservationReleased 4 -> 6

