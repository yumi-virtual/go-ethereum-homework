// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract Counter2 {
    uint256 public count;

    function increment() public {
        count += 1;
    }

    function get() public view returns (uint256) {
        return count;
    }

}