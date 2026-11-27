# L14-morpho verification (round 1): FAIL

HEAD 1c5ec0c, clean worktree (git status --porcelain empty before this report).

| Check | Result |
|---|---|
| make ci | FAIL: `internal/adapters/evm` TestD28_AnUnderwaterMorphoPositionIsFilledAndTheShortfallIsReportedAsBadDebt (reproducible, 2 of 2 reruns); fmt, vet, lint, staticcheck pass, all other Go packages pass |
| make forge-test | FAIL: 153/153 non-fork pass; fork suite 58 pass, 6 fail (see below) |
| STAGE=L14-morpho make trace | OK, 6 of 6 IDs |
| test_integrity 25a457e..HEAD | OK, no test file changed |
| make mutation | skipped: lane has no internal/domain code |
| Frozen packages vs main | no diff in domain/shared, domain/events, ports, app, contracts/src/interfaces |
| README Morpho section, VERSIONS.md (morpho-blue v1.0.0 55d2d99), dump testdata/fork/base-41751727.json | present |

## Failing tests (all documented by implementer as BLOCKED D-L14-04; no red-fix yet)
1. Forge `vm.expectRevert(bytes4)` with the bare selector of argument-carrying errors: test_FR_MOR_03_BelowTheTriggerIsRefused_BelowTrigger, test_FR_MOR_03_TriggerOfOneDeploymentDoesNotAffectAnother, test_FR_MOR_03_AFillThatWorsensHealthIsRefused_WouldWorsenHealth, test_D28_FloorUsesTheMorphoOracle_BelowFloorIsRefusedByTheEscrow, testFuzz_FR_MOR_03_FillsNeverLeaveThePositionLessHealthy. Test defect: use encoded args or expectPartialRevert. The fuzz test also feeds discounts above cap.
2. Underwater fills below Morpho's liquidation incentive price: forge test_D28_UnderwaterPositionIsFilledAndTheShortfallIsReportedAsBadDebt_D53 (FillBelowLiquidationPrice(4.7e9, 4.5e9)) and Go TestD28_AnUnderwaterMorphoPosition... . Morpho Blue releases collateral of an above-LLTV position only through liquidate at LIF, so the adapter reverts. Tests ask for a price D-27/D-28 allow but Morpho cannot give. Needs a test-author red-fix (fill at or above incentive price) or an explicit spec decision that underwater Morpho fills are bounded by the LIF (note: this narrows D-27 "underwater fill allowed to cap loss" for Morpho; orchestrator should record it as a decision).

Not fully reviewed beyond the above: remaining requirements (FR-MOR-01..06) have passing tests for authorization, phase gating, trigger, cap, dedupe, LiquidatedElsewhere watcher, gateway, and offline load-state; scenario 02 test passes within the evm and watcher packages.
