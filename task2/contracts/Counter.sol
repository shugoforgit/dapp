// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

/**
 * @title Counter
 * @dev 一个简单的计数器智能合约
 * @author DApp Developer
 */
contract Counter {
    // 状态变量：存储计数值
    uint256 private _count;
    
    // 合约所有者
    address public owner;
    
    // 事件：当计数器增加时触发
    event CountIncreased(uint256 newCount, address indexed user);
    
    // 事件：当计数器减少时触发
    event CountDecreased(uint256 newCount, address indexed user);
    
    // 事件：当计数器重置时触发
    event CountReset(address indexed user);
    
    // 修饰符：只有所有者可以执行
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner can perform this action");
        _;
    }
    
    /**
     * @dev 构造函数，初始化计数器
     */
    constructor() {
        _count = 0;
        owner = msg.sender;
    }
    
    /**
     * @dev 增加计数器
     */
    function increment() public {
        _count += 1;
        emit CountIncreased(_count, msg.sender);
    }
    
    /**
     * @dev 减少计数器
     */
    function decrement() public {
        require(_count > 0, "Counter cannot be negative");
        _count -= 1;
        emit CountDecreased(_count, msg.sender);
    }
    
    /**
     * @dev 增加指定数量
     * @param amount 要增加的数量
     */
    function incrementBy(uint256 amount) public {
        require(amount > 0, "Amount must be greater than 0");
        _count += amount;
        emit CountIncreased(_count, msg.sender);
    }
    
    /**
     * @dev 减少指定数量
     * @param amount 要减少的数量
     */
    function decrementBy(uint256 amount) public {
        require(amount > 0, "Amount must be greater than 0");
        require(_count >= amount, "Insufficient count to decrement");
        _count -= amount;
        emit CountDecreased(_count, msg.sender);
    }
    
    /**
     * @dev 重置计数器（只有所有者可以执行）
     */
    function reset() public onlyOwner {
        _count = 0;
        emit CountReset(msg.sender);
    }
    
    /**
     * @dev 获取当前计数值
     * @return 当前计数值
     */
    function getCount() public view returns (uint256) {
        return _count;
    }
    
    /**
     * @dev 转移合约所有权
     * @param newOwner 新所有者地址
     */
    function transferOwnership(address newOwner) public onlyOwner {
        require(newOwner != address(0), "New owner cannot be zero address");
        owner = newOwner;
    }
}
