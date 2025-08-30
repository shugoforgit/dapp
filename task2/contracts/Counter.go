// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// ContractsMetaData contains all meta data concerning the Contracts contract.
var ContractsMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newCount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"CountDecreased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newCount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"CountIncreased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"CountReset\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"decrement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decrementBy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"increment\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"incrementBy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b505f5f819055503360015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550610a6c806100625f395ff3fe608060405234801561000f575f5ffd5b5060043610610086575f3560e01c8063a87d942c11610059578063a87d942c146100ea578063d09de08a14610108578063d826f88f14610112578063f2fde38b1461011c57610086565b806303df179c1461008a5780632baeceb7146100a65780633721b1d8146100b05780638da5cb5b146100cc575b5f5ffd5b6100a4600480360381019061009f9190610665565b610138565b005b6100ae6101e3565b005b6100ca60048036038101906100c59190610665565b61028f565b005b6100d461037e565b6040516100e191906106cf565b60405180910390f35b6100f26103a3565b6040516100ff91906106f7565b60405180910390f35b6101106103ab565b005b61011a610414565b005b6101366004803603810190610131919061073a565b6104ee565b005b5f811161017a576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610171906107bf565b60405180910390fd5b805f5f82825461018a919061080a565b925050819055503373ffffffffffffffffffffffffffffffffffffffff167ff460188d4f685d0830992f7cc91050b3d1929947e6bd0bd69bf748efd1c82af95f546040516101d891906106f7565b60405180910390a250565b5f5f5411610226576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161021d90610887565b60405180910390fd5b60015f5f82825461023791906108a5565b925050819055503373ffffffffffffffffffffffffffffffffffffffff167fc68dc0eb9ae22e041bf07df4e8cf6285503ecab49eca5941d9897c76910a960a5f5460405161028591906106f7565b60405180910390a2565b5f81116102d1576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016102c8906107bf565b60405180910390fd5b805f541015610315576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161030c90610922565b60405180910390fd5b805f5f82825461032591906108a5565b925050819055503373ffffffffffffffffffffffffffffffffffffffff167fc68dc0eb9ae22e041bf07df4e8cf6285503ecab49eca5941d9897c76910a960a5f5460405161037391906106f7565b60405180910390a250565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b5f5f54905090565b60015f5f8282546103bc919061080a565b925050819055503373ffffffffffffffffffffffffffffffffffffffff167ff460188d4f685d0830992f7cc91050b3d1929947e6bd0bd69bf748efd1c82af95f5460405161040a91906106f7565b60405180910390a2565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146104a3576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161049a906109b0565b60405180910390fd5b5f5f819055503373ffffffffffffffffffffffffffffffffffffffff167fa5ee6258204973c56c5a39c4ac31e61723f410d84f9e8117ba52b76b7cea990c60405160405180910390a2565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461057d576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610574906109b0565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16036105eb576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016105e290610a18565b60405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b5f5ffd5b5f819050919050565b61064481610632565b811461064e575f5ffd5b50565b5f8135905061065f8161063b565b92915050565b5f6020828403121561067a5761067961062e565b5b5f61068784828501610651565b91505092915050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6106b982610690565b9050919050565b6106c9816106af565b82525050565b5f6020820190506106e25f8301846106c0565b92915050565b6106f181610632565b82525050565b5f60208201905061070a5f8301846106e8565b92915050565b610719816106af565b8114610723575f5ffd5b50565b5f8135905061073481610710565b92915050565b5f6020828403121561074f5761074e61062e565b5b5f61075c84828501610726565b91505092915050565b5f82825260208201905092915050565b7f416d6f756e74206d7573742062652067726561746572207468616e20300000005f82015250565b5f6107a9601d83610765565b91506107b482610775565b602082019050919050565b5f6020820190508181035f8301526107d68161079d565b9050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f61081482610632565b915061081f83610632565b9250828201905080821115610837576108366107dd565b5b92915050565b7f436f756e7465722063616e6e6f74206265206e656761746976650000000000005f82015250565b5f610871601a83610765565b915061087c8261083d565b602082019050919050565b5f6020820190508181035f83015261089e81610865565b9050919050565b5f6108af82610632565b91506108ba83610632565b92508282039050818111156108d2576108d16107dd565b5b92915050565b7f496e73756666696369656e7420636f756e7420746f2064656372656d656e74005f82015250565b5f61090c601f83610765565b9150610917826108d8565b602082019050919050565b5f6020820190508181035f83015261093981610900565b9050919050565b7f4f6e6c79206f776e65722063616e20706572666f726d207468697320616374695f8201527f6f6e000000000000000000000000000000000000000000000000000000000000602082015250565b5f61099a602283610765565b91506109a582610940565b604082019050919050565b5f6020820190508181035f8301526109c78161098e565b9050919050565b7f4e6577206f776e65722063616e6e6f74206265207a65726f20616464726573735f82015250565b5f610a02602083610765565b9150610a0d826109ce565b602082019050919050565b5f6020820190508181035f830152610a2f816109f6565b905091905056fea26469706673582212202a918544a2a1124bc277d75cad461d2c084a231e6525b1eafbc5705777e1269164736f6c634300081e0033",
}

// ContractsABI is the input ABI used to generate the binding from.
// Deprecated: Use ContractsMetaData.ABI instead.
var ContractsABI = ContractsMetaData.ABI

// ContractsBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ContractsMetaData.Bin instead.
var ContractsBin = ContractsMetaData.Bin

// DeployContracts deploys a new Ethereum contract, binding an instance of Contracts to it.
func DeployContracts(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Contracts, error) {
	parsed, err := ContractsMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ContractsBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Contracts{ContractsCaller: ContractsCaller{contract: contract}, ContractsTransactor: ContractsTransactor{contract: contract}, ContractsFilterer: ContractsFilterer{contract: contract}}, nil
}

// Contracts is an auto generated Go binding around an Ethereum contract.
type Contracts struct {
	ContractsCaller     // Read-only binding to the contract
	ContractsTransactor // Write-only binding to the contract
	ContractsFilterer   // Log filterer for contract events
}

// ContractsCaller is an auto generated read-only Go binding around an Ethereum contract.
type ContractsCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ContractsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ContractsTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ContractsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ContractsFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ContractsSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ContractsSession struct {
	Contract     *Contracts        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ContractsCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ContractsCallerSession struct {
	Contract *ContractsCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// ContractsTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ContractsTransactorSession struct {
	Contract     *ContractsTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// ContractsRaw is an auto generated low-level Go binding around an Ethereum contract.
type ContractsRaw struct {
	Contract *Contracts // Generic contract binding to access the raw methods on
}

// ContractsCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ContractsCallerRaw struct {
	Contract *ContractsCaller // Generic read-only contract binding to access the raw methods on
}

// ContractsTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ContractsTransactorRaw struct {
	Contract *ContractsTransactor // Generic write-only contract binding to access the raw methods on
}

// NewContracts creates a new instance of Contracts, bound to a specific deployed contract.
func NewContracts(address common.Address, backend bind.ContractBackend) (*Contracts, error) {
	contract, err := bindContracts(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Contracts{ContractsCaller: ContractsCaller{contract: contract}, ContractsTransactor: ContractsTransactor{contract: contract}, ContractsFilterer: ContractsFilterer{contract: contract}}, nil
}

// NewContractsCaller creates a new read-only instance of Contracts, bound to a specific deployed contract.
func NewContractsCaller(address common.Address, caller bind.ContractCaller) (*ContractsCaller, error) {
	contract, err := bindContracts(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ContractsCaller{contract: contract}, nil
}

// NewContractsTransactor creates a new write-only instance of Contracts, bound to a specific deployed contract.
func NewContractsTransactor(address common.Address, transactor bind.ContractTransactor) (*ContractsTransactor, error) {
	contract, err := bindContracts(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ContractsTransactor{contract: contract}, nil
}

// NewContractsFilterer creates a new log filterer instance of Contracts, bound to a specific deployed contract.
func NewContractsFilterer(address common.Address, filterer bind.ContractFilterer) (*ContractsFilterer, error) {
	contract, err := bindContracts(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ContractsFilterer{contract: contract}, nil
}

// bindContracts binds a generic wrapper to an already deployed contract.
func bindContracts(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ContractsMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Contracts *ContractsRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Contracts.Contract.ContractsCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Contracts *ContractsRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contracts.Contract.ContractsTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Contracts *ContractsRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Contracts.Contract.ContractsTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Contracts *ContractsCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Contracts.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Contracts *ContractsTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contracts.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Contracts *ContractsTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Contracts.Contract.contract.Transact(opts, method, params...)
}

// GetCount is a free data retrieval call binding the contract method 0xa87d942c.
//
// Solidity: function getCount() view returns(uint256)
func (_Contracts *ContractsCaller) GetCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Contracts.contract.Call(opts, &out, "getCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCount is a free data retrieval call binding the contract method 0xa87d942c.
//
// Solidity: function getCount() view returns(uint256)
func (_Contracts *ContractsSession) GetCount() (*big.Int, error) {
	return _Contracts.Contract.GetCount(&_Contracts.CallOpts)
}

// GetCount is a free data retrieval call binding the contract method 0xa87d942c.
//
// Solidity: function getCount() view returns(uint256)
func (_Contracts *ContractsCallerSession) GetCount() (*big.Int, error) {
	return _Contracts.Contract.GetCount(&_Contracts.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Contracts *ContractsCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Contracts.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Contracts *ContractsSession) Owner() (common.Address, error) {
	return _Contracts.Contract.Owner(&_Contracts.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Contracts *ContractsCallerSession) Owner() (common.Address, error) {
	return _Contracts.Contract.Owner(&_Contracts.CallOpts)
}

// Decrement is a paid mutator transaction binding the contract method 0x2baeceb7.
//
// Solidity: function decrement() returns()
func (_Contracts *ContractsTransactor) Decrement(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contracts.contract.Transact(opts, "decrement")
}

// Decrement is a paid mutator transaction binding the contract method 0x2baeceb7.
//
// Solidity: function decrement() returns()
func (_Contracts *ContractsSession) Decrement() (*types.Transaction, error) {
	return _Contracts.Contract.Decrement(&_Contracts.TransactOpts)
}

// Decrement is a paid mutator transaction binding the contract method 0x2baeceb7.
//
// Solidity: function decrement() returns()
func (_Contracts *ContractsTransactorSession) Decrement() (*types.Transaction, error) {
	return _Contracts.Contract.Decrement(&_Contracts.TransactOpts)
}

// DecrementBy is a paid mutator transaction binding the contract method 0x3721b1d8.
//
// Solidity: function decrementBy(uint256 amount) returns()
func (_Contracts *ContractsTransactor) DecrementBy(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Contracts.contract.Transact(opts, "decrementBy", amount)
}

// DecrementBy is a paid mutator transaction binding the contract method 0x3721b1d8.
//
// Solidity: function decrementBy(uint256 amount) returns()
func (_Contracts *ContractsSession) DecrementBy(amount *big.Int) (*types.Transaction, error) {
	return _Contracts.Contract.DecrementBy(&_Contracts.TransactOpts, amount)
}

// DecrementBy is a paid mutator transaction binding the contract method 0x3721b1d8.
//
// Solidity: function decrementBy(uint256 amount) returns()
func (_Contracts *ContractsTransactorSession) DecrementBy(amount *big.Int) (*types.Transaction, error) {
	return _Contracts.Contract.DecrementBy(&_Contracts.TransactOpts, amount)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Contracts *ContractsTransactor) Increment(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contracts.contract.Transact(opts, "increment")
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Contracts *ContractsSession) Increment() (*types.Transaction, error) {
	return _Contracts.Contract.Increment(&_Contracts.TransactOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Contracts *ContractsTransactorSession) Increment() (*types.Transaction, error) {
	return _Contracts.Contract.Increment(&_Contracts.TransactOpts)
}

// IncrementBy is a paid mutator transaction binding the contract method 0x03df179c.
//
// Solidity: function incrementBy(uint256 amount) returns()
func (_Contracts *ContractsTransactor) IncrementBy(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Contracts.contract.Transact(opts, "incrementBy", amount)
}

// IncrementBy is a paid mutator transaction binding the contract method 0x03df179c.
//
// Solidity: function incrementBy(uint256 amount) returns()
func (_Contracts *ContractsSession) IncrementBy(amount *big.Int) (*types.Transaction, error) {
	return _Contracts.Contract.IncrementBy(&_Contracts.TransactOpts, amount)
}

// IncrementBy is a paid mutator transaction binding the contract method 0x03df179c.
//
// Solidity: function incrementBy(uint256 amount) returns()
func (_Contracts *ContractsTransactorSession) IncrementBy(amount *big.Int) (*types.Transaction, error) {
	return _Contracts.Contract.IncrementBy(&_Contracts.TransactOpts, amount)
}

// Reset is a paid mutator transaction binding the contract method 0xd826f88f.
//
// Solidity: function reset() returns()
func (_Contracts *ContractsTransactor) Reset(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contracts.contract.Transact(opts, "reset")
}

// Reset is a paid mutator transaction binding the contract method 0xd826f88f.
//
// Solidity: function reset() returns()
func (_Contracts *ContractsSession) Reset() (*types.Transaction, error) {
	return _Contracts.Contract.Reset(&_Contracts.TransactOpts)
}

// Reset is a paid mutator transaction binding the contract method 0xd826f88f.
//
// Solidity: function reset() returns()
func (_Contracts *ContractsTransactorSession) Reset() (*types.Transaction, error) {
	return _Contracts.Contract.Reset(&_Contracts.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Contracts *ContractsTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Contracts.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Contracts *ContractsSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Contracts.Contract.TransferOwnership(&_Contracts.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Contracts *ContractsTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Contracts.Contract.TransferOwnership(&_Contracts.TransactOpts, newOwner)
}

// ContractsCountDecreasedIterator is returned from FilterCountDecreased and is used to iterate over the raw logs and unpacked data for CountDecreased events raised by the Contracts contract.
type ContractsCountDecreasedIterator struct {
	Event *ContractsCountDecreased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ContractsCountDecreasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ContractsCountDecreased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ContractsCountDecreased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ContractsCountDecreasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ContractsCountDecreasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ContractsCountDecreased represents a CountDecreased event raised by the Contracts contract.
type ContractsCountDecreased struct {
	NewCount *big.Int
	User     common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCountDecreased is a free log retrieval operation binding the contract event 0xc68dc0eb9ae22e041bf07df4e8cf6285503ecab49eca5941d9897c76910a960a.
//
// Solidity: event CountDecreased(uint256 newCount, address indexed user)
func (_Contracts *ContractsFilterer) FilterCountDecreased(opts *bind.FilterOpts, user []common.Address) (*ContractsCountDecreasedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Contracts.contract.FilterLogs(opts, "CountDecreased", userRule)
	if err != nil {
		return nil, err
	}
	return &ContractsCountDecreasedIterator{contract: _Contracts.contract, event: "CountDecreased", logs: logs, sub: sub}, nil
}

// WatchCountDecreased is a free log subscription operation binding the contract event 0xc68dc0eb9ae22e041bf07df4e8cf6285503ecab49eca5941d9897c76910a960a.
//
// Solidity: event CountDecreased(uint256 newCount, address indexed user)
func (_Contracts *ContractsFilterer) WatchCountDecreased(opts *bind.WatchOpts, sink chan<- *ContractsCountDecreased, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Contracts.contract.WatchLogs(opts, "CountDecreased", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ContractsCountDecreased)
				if err := _Contracts.contract.UnpackLog(event, "CountDecreased", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCountDecreased is a log parse operation binding the contract event 0xc68dc0eb9ae22e041bf07df4e8cf6285503ecab49eca5941d9897c76910a960a.
//
// Solidity: event CountDecreased(uint256 newCount, address indexed user)
func (_Contracts *ContractsFilterer) ParseCountDecreased(log types.Log) (*ContractsCountDecreased, error) {
	event := new(ContractsCountDecreased)
	if err := _Contracts.contract.UnpackLog(event, "CountDecreased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ContractsCountIncreasedIterator is returned from FilterCountIncreased and is used to iterate over the raw logs and unpacked data for CountIncreased events raised by the Contracts contract.
type ContractsCountIncreasedIterator struct {
	Event *ContractsCountIncreased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ContractsCountIncreasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ContractsCountIncreased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ContractsCountIncreased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ContractsCountIncreasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ContractsCountIncreasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ContractsCountIncreased represents a CountIncreased event raised by the Contracts contract.
type ContractsCountIncreased struct {
	NewCount *big.Int
	User     common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCountIncreased is a free log retrieval operation binding the contract event 0xf460188d4f685d0830992f7cc91050b3d1929947e6bd0bd69bf748efd1c82af9.
//
// Solidity: event CountIncreased(uint256 newCount, address indexed user)
func (_Contracts *ContractsFilterer) FilterCountIncreased(opts *bind.FilterOpts, user []common.Address) (*ContractsCountIncreasedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Contracts.contract.FilterLogs(opts, "CountIncreased", userRule)
	if err != nil {
		return nil, err
	}
	return &ContractsCountIncreasedIterator{contract: _Contracts.contract, event: "CountIncreased", logs: logs, sub: sub}, nil
}

// WatchCountIncreased is a free log subscription operation binding the contract event 0xf460188d4f685d0830992f7cc91050b3d1929947e6bd0bd69bf748efd1c82af9.
//
// Solidity: event CountIncreased(uint256 newCount, address indexed user)
func (_Contracts *ContractsFilterer) WatchCountIncreased(opts *bind.WatchOpts, sink chan<- *ContractsCountIncreased, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Contracts.contract.WatchLogs(opts, "CountIncreased", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ContractsCountIncreased)
				if err := _Contracts.contract.UnpackLog(event, "CountIncreased", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCountIncreased is a log parse operation binding the contract event 0xf460188d4f685d0830992f7cc91050b3d1929947e6bd0bd69bf748efd1c82af9.
//
// Solidity: event CountIncreased(uint256 newCount, address indexed user)
func (_Contracts *ContractsFilterer) ParseCountIncreased(log types.Log) (*ContractsCountIncreased, error) {
	event := new(ContractsCountIncreased)
	if err := _Contracts.contract.UnpackLog(event, "CountIncreased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ContractsCountResetIterator is returned from FilterCountReset and is used to iterate over the raw logs and unpacked data for CountReset events raised by the Contracts contract.
type ContractsCountResetIterator struct {
	Event *ContractsCountReset // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ContractsCountResetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ContractsCountReset)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ContractsCountReset)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ContractsCountResetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ContractsCountResetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ContractsCountReset represents a CountReset event raised by the Contracts contract.
type ContractsCountReset struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterCountReset is a free log retrieval operation binding the contract event 0xa5ee6258204973c56c5a39c4ac31e61723f410d84f9e8117ba52b76b7cea990c.
//
// Solidity: event CountReset(address indexed user)
func (_Contracts *ContractsFilterer) FilterCountReset(opts *bind.FilterOpts, user []common.Address) (*ContractsCountResetIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Contracts.contract.FilterLogs(opts, "CountReset", userRule)
	if err != nil {
		return nil, err
	}
	return &ContractsCountResetIterator{contract: _Contracts.contract, event: "CountReset", logs: logs, sub: sub}, nil
}

// WatchCountReset is a free log subscription operation binding the contract event 0xa5ee6258204973c56c5a39c4ac31e61723f410d84f9e8117ba52b76b7cea990c.
//
// Solidity: event CountReset(address indexed user)
func (_Contracts *ContractsFilterer) WatchCountReset(opts *bind.WatchOpts, sink chan<- *ContractsCountReset, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Contracts.contract.WatchLogs(opts, "CountReset", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ContractsCountReset)
				if err := _Contracts.contract.UnpackLog(event, "CountReset", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCountReset is a log parse operation binding the contract event 0xa5ee6258204973c56c5a39c4ac31e61723f410d84f9e8117ba52b76b7cea990c.
//
// Solidity: event CountReset(address indexed user)
func (_Contracts *ContractsFilterer) ParseCountReset(log types.Log) (*ContractsCountReset, error) {
	event := new(ContractsCountReset)
	if err := _Contracts.contract.UnpackLog(event, "CountReset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
