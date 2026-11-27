# L9-app verification report

Result: FAIL (gate precondition)

`git status --porcelain` at HEAD 504f597 shows uncommitted and untracked work. Gates must pass on committed HEAD, so no further gates were run.

Modified: cmd/liqfacility/compose.go, cmd/liqfacility/main.go, docs/decisions.md, internal/app/facility/facility.go, internal/domain/capacity/{book,commitment,lifecycle,reserve,views}.go, internal/domain/liquidation/{request,request_support}.go
Deleted: internal/app/facility/stub.go
Untracked: all non-test implementation under internal/app/{auction,capacity,escrow,kit,liquidation,scheduler}, the *sweep_test.go files, internal/apptest/{fault,scenario}.go, internal/domain/capacity/cow_test.go, internal/domain/liquidation/updated_test.go

HEAD contains only the red commits (4d01d3c, 504f597) on top of main. The implementation is not committed.

Not run: make ci, make trace, test_integrity, make mutation, and the spec review.
