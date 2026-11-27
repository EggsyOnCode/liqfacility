// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {FacilityVersion} from "../src/FacilityVersion.sol";

contract SkeletonTest is Test {
    function test_Skeleton_ProjectCompilesAndRuns() public pure {
        assertEq(FacilityVersion.SKELETON_REVISION, 1);
    }
}
