// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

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

// IFacilityEscrowFill is an auto generated low-level Go binding around an user-defined struct.
type IFacilityEscrowFill struct {
	FillId         [32]byte
	LockRef        [32]byte
	Venue          common.Address
	PositionId     [32]byte
	Provider       common.Address
	CollateralQty  *big.Int
	UsdcAmount     *big.Int
	MaxDiscountBps uint16
}

// FacilityEscrowMetaData contains all meta data concerning the FacilityEscrow contract.
var FacilityEscrowMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"usdc_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"operator_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"deposit\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"freeBalanceOf\",\"inputs\":[{\"name\":\"provider\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isFillSettled\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isVenueAllowed\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lock\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"provider\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"lockOf\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"provider\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lockedBalanceOf\",\"inputs\":[{\"name\":\"provider\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"operator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setOperator\",\"inputs\":[{\"name\":\"newOperator\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setVenue\",\"inputs\":[{\"name\":\"venue\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"allowed\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"settleFill\",\"inputs\":[{\"name\":\"fill\",\"type\":\"tuple\",\"internalType\":\"structIFacilityEscrow.Fill\",\"components\":[{\"name\":\"fillId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"lockRef\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"venue\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"provider\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"usdcAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxDiscountBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]}],\"outputs\":[{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"excessToBorrower\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"totalBalanceOf\",\"inputs\":[{\"name\":\"provider\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unlock\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"released\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"usdc\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Deposited\",\"inputs\":[{\"name\":\"provider\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FillSettled\",\"inputs\":[{\"name\":\"fillId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"venue\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"provider\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"usdcPaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"excessToBorrower\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Locked\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"provider\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorChanged\",\"inputs\":[{\"name\":\"previousOperator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOperator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unlocked\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"provider\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VenueSet\",\"inputs\":[{\"name\":\"venue\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"allowed\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdrawn\",\"inputs\":[{\"name\":\"provider\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"BelowFloor\",\"inputs\":[{\"name\":\"impliedPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"floorPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"FillAlreadySettled\",\"inputs\":[{\"name\":\"fillId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"InsufficientFreeBalance\",\"inputs\":[{\"name\":\"free\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InsufficientLockedBalance\",\"inputs\":[{\"name\":\"locked\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidDiscount\",\"inputs\":[{\"name\":\"maxDiscountBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"type\":\"error\",\"name\":\"LockConflict\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"LockNotFound\",\"inputs\":[{\"name\":\"lockRef\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"NotOperator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"TransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"VenueNotAllowed\",\"inputs\":[{\"name\":\"venue\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ZeroAmount\",\"inputs\":[]}]",
}

// FacilityEscrowABI is the input ABI used to generate the binding from.
// Deprecated: Use FacilityEscrowMetaData.ABI instead.
var FacilityEscrowABI = FacilityEscrowMetaData.ABI

// FacilityEscrow is an auto generated Go binding around an Ethereum contract.
type FacilityEscrow struct {
	FacilityEscrowCaller     // Read-only binding to the contract
	FacilityEscrowTransactor // Write-only binding to the contract
	FacilityEscrowFilterer   // Log filterer for contract events
}

// FacilityEscrowCaller is an auto generated read-only Go binding around an Ethereum contract.
type FacilityEscrowCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FacilityEscrowTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FacilityEscrowTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FacilityEscrowFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FacilityEscrowFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FacilityEscrowSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FacilityEscrowSession struct {
	Contract     *FacilityEscrow   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FacilityEscrowCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FacilityEscrowCallerSession struct {
	Contract *FacilityEscrowCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// FacilityEscrowTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FacilityEscrowTransactorSession struct {
	Contract     *FacilityEscrowTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// FacilityEscrowRaw is an auto generated low-level Go binding around an Ethereum contract.
type FacilityEscrowRaw struct {
	Contract *FacilityEscrow // Generic contract binding to access the raw methods on
}

// FacilityEscrowCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FacilityEscrowCallerRaw struct {
	Contract *FacilityEscrowCaller // Generic read-only contract binding to access the raw methods on
}

// FacilityEscrowTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FacilityEscrowTransactorRaw struct {
	Contract *FacilityEscrowTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFacilityEscrow creates a new instance of FacilityEscrow, bound to a specific deployed contract.
func NewFacilityEscrow(address common.Address, backend bind.ContractBackend) (*FacilityEscrow, error) {
	contract, err := bindFacilityEscrow(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrow{FacilityEscrowCaller: FacilityEscrowCaller{contract: contract}, FacilityEscrowTransactor: FacilityEscrowTransactor{contract: contract}, FacilityEscrowFilterer: FacilityEscrowFilterer{contract: contract}}, nil
}

// NewFacilityEscrowCaller creates a new read-only instance of FacilityEscrow, bound to a specific deployed contract.
func NewFacilityEscrowCaller(address common.Address, caller bind.ContractCaller) (*FacilityEscrowCaller, error) {
	contract, err := bindFacilityEscrow(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowCaller{contract: contract}, nil
}

// NewFacilityEscrowTransactor creates a new write-only instance of FacilityEscrow, bound to a specific deployed contract.
func NewFacilityEscrowTransactor(address common.Address, transactor bind.ContractTransactor) (*FacilityEscrowTransactor, error) {
	contract, err := bindFacilityEscrow(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowTransactor{contract: contract}, nil
}

// NewFacilityEscrowFilterer creates a new log filterer instance of FacilityEscrow, bound to a specific deployed contract.
func NewFacilityEscrowFilterer(address common.Address, filterer bind.ContractFilterer) (*FacilityEscrowFilterer, error) {
	contract, err := bindFacilityEscrow(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowFilterer{contract: contract}, nil
}

// bindFacilityEscrow binds a generic wrapper to an already deployed contract.
func bindFacilityEscrow(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FacilityEscrowMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FacilityEscrow *FacilityEscrowRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FacilityEscrow.Contract.FacilityEscrowCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FacilityEscrow *FacilityEscrowRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.FacilityEscrowTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FacilityEscrow *FacilityEscrowRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.FacilityEscrowTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FacilityEscrow *FacilityEscrowCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FacilityEscrow.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FacilityEscrow *FacilityEscrowTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FacilityEscrow *FacilityEscrowTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.contract.Transact(opts, method, params...)
}

// FreeBalanceOf is a free data retrieval call binding the contract method 0x543e9954.
//
// Solidity: function freeBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowCaller) FreeBalanceOf(opts *bind.CallOpts, provider common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "freeBalanceOf", provider)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FreeBalanceOf is a free data retrieval call binding the contract method 0x543e9954.
//
// Solidity: function freeBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowSession) FreeBalanceOf(provider common.Address) (*big.Int, error) {
	return _FacilityEscrow.Contract.FreeBalanceOf(&_FacilityEscrow.CallOpts, provider)
}

// FreeBalanceOf is a free data retrieval call binding the contract method 0x543e9954.
//
// Solidity: function freeBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowCallerSession) FreeBalanceOf(provider common.Address) (*big.Int, error) {
	return _FacilityEscrow.Contract.FreeBalanceOf(&_FacilityEscrow.CallOpts, provider)
}

// IsFillSettled is a free data retrieval call binding the contract method 0x0ac0c6c5.
//
// Solidity: function isFillSettled(bytes32 ) view returns(bool)
func (_FacilityEscrow *FacilityEscrowCaller) IsFillSettled(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "isFillSettled", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFillSettled is a free data retrieval call binding the contract method 0x0ac0c6c5.
//
// Solidity: function isFillSettled(bytes32 ) view returns(bool)
func (_FacilityEscrow *FacilityEscrowSession) IsFillSettled(arg0 [32]byte) (bool, error) {
	return _FacilityEscrow.Contract.IsFillSettled(&_FacilityEscrow.CallOpts, arg0)
}

// IsFillSettled is a free data retrieval call binding the contract method 0x0ac0c6c5.
//
// Solidity: function isFillSettled(bytes32 ) view returns(bool)
func (_FacilityEscrow *FacilityEscrowCallerSession) IsFillSettled(arg0 [32]byte) (bool, error) {
	return _FacilityEscrow.Contract.IsFillSettled(&_FacilityEscrow.CallOpts, arg0)
}

// IsVenueAllowed is a free data retrieval call binding the contract method 0x6e3014b3.
//
// Solidity: function isVenueAllowed(address ) view returns(bool)
func (_FacilityEscrow *FacilityEscrowCaller) IsVenueAllowed(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "isVenueAllowed", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsVenueAllowed is a free data retrieval call binding the contract method 0x6e3014b3.
//
// Solidity: function isVenueAllowed(address ) view returns(bool)
func (_FacilityEscrow *FacilityEscrowSession) IsVenueAllowed(arg0 common.Address) (bool, error) {
	return _FacilityEscrow.Contract.IsVenueAllowed(&_FacilityEscrow.CallOpts, arg0)
}

// IsVenueAllowed is a free data retrieval call binding the contract method 0x6e3014b3.
//
// Solidity: function isVenueAllowed(address ) view returns(bool)
func (_FacilityEscrow *FacilityEscrowCallerSession) IsVenueAllowed(arg0 common.Address) (bool, error) {
	return _FacilityEscrow.Contract.IsVenueAllowed(&_FacilityEscrow.CallOpts, arg0)
}

// LockOf is a free data retrieval call binding the contract method 0x08f046f7.
//
// Solidity: function lockOf(bytes32 lockRef) view returns(address provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowCaller) LockOf(opts *bind.CallOpts, lockRef [32]byte) (struct {
	Provider common.Address
	Amount   *big.Int
}, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "lockOf", lockRef)

	outstruct := new(struct {
		Provider common.Address
		Amount   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Provider = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Amount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// LockOf is a free data retrieval call binding the contract method 0x08f046f7.
//
// Solidity: function lockOf(bytes32 lockRef) view returns(address provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowSession) LockOf(lockRef [32]byte) (struct {
	Provider common.Address
	Amount   *big.Int
}, error) {
	return _FacilityEscrow.Contract.LockOf(&_FacilityEscrow.CallOpts, lockRef)
}

// LockOf is a free data retrieval call binding the contract method 0x08f046f7.
//
// Solidity: function lockOf(bytes32 lockRef) view returns(address provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowCallerSession) LockOf(lockRef [32]byte) (struct {
	Provider common.Address
	Amount   *big.Int
}, error) {
	return _FacilityEscrow.Contract.LockOf(&_FacilityEscrow.CallOpts, lockRef)
}

// LockedBalanceOf is a free data retrieval call binding the contract method 0x59355736.
//
// Solidity: function lockedBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowCaller) LockedBalanceOf(opts *bind.CallOpts, provider common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "lockedBalanceOf", provider)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LockedBalanceOf is a free data retrieval call binding the contract method 0x59355736.
//
// Solidity: function lockedBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowSession) LockedBalanceOf(provider common.Address) (*big.Int, error) {
	return _FacilityEscrow.Contract.LockedBalanceOf(&_FacilityEscrow.CallOpts, provider)
}

// LockedBalanceOf is a free data retrieval call binding the contract method 0x59355736.
//
// Solidity: function lockedBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowCallerSession) LockedBalanceOf(provider common.Address) (*big.Int, error) {
	return _FacilityEscrow.Contract.LockedBalanceOf(&_FacilityEscrow.CallOpts, provider)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_FacilityEscrow *FacilityEscrowCaller) Operator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "operator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_FacilityEscrow *FacilityEscrowSession) Operator() (common.Address, error) {
	return _FacilityEscrow.Contract.Operator(&_FacilityEscrow.CallOpts)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_FacilityEscrow *FacilityEscrowCallerSession) Operator() (common.Address, error) {
	return _FacilityEscrow.Contract.Operator(&_FacilityEscrow.CallOpts)
}

// TotalBalanceOf is a free data retrieval call binding the contract method 0x4b0ee02a.
//
// Solidity: function totalBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowCaller) TotalBalanceOf(opts *bind.CallOpts, provider common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "totalBalanceOf", provider)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalBalanceOf is a free data retrieval call binding the contract method 0x4b0ee02a.
//
// Solidity: function totalBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowSession) TotalBalanceOf(provider common.Address) (*big.Int, error) {
	return _FacilityEscrow.Contract.TotalBalanceOf(&_FacilityEscrow.CallOpts, provider)
}

// TotalBalanceOf is a free data retrieval call binding the contract method 0x4b0ee02a.
//
// Solidity: function totalBalanceOf(address provider) view returns(uint256)
func (_FacilityEscrow *FacilityEscrowCallerSession) TotalBalanceOf(provider common.Address) (*big.Int, error) {
	return _FacilityEscrow.Contract.TotalBalanceOf(&_FacilityEscrow.CallOpts, provider)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_FacilityEscrow *FacilityEscrowCaller) Usdc(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FacilityEscrow.contract.Call(opts, &out, "usdc")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_FacilityEscrow *FacilityEscrowSession) Usdc() (common.Address, error) {
	return _FacilityEscrow.Contract.Usdc(&_FacilityEscrow.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_FacilityEscrow *FacilityEscrowCallerSession) Usdc() (common.Address, error) {
	return _FacilityEscrow.Contract.Usdc(&_FacilityEscrow.CallOpts)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowTransactor) Deposit(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "deposit", amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Deposit(&_FacilityEscrow.TransactOpts, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowTransactorSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Deposit(&_FacilityEscrow.TransactOpts, amount)
}

// Lock is a paid mutator transaction binding the contract method 0x0899146b.
//
// Solidity: function lock(bytes32 lockRef, address provider, uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowTransactor) Lock(opts *bind.TransactOpts, lockRef [32]byte, provider common.Address, amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "lock", lockRef, provider, amount)
}

// Lock is a paid mutator transaction binding the contract method 0x0899146b.
//
// Solidity: function lock(bytes32 lockRef, address provider, uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowSession) Lock(lockRef [32]byte, provider common.Address, amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Lock(&_FacilityEscrow.TransactOpts, lockRef, provider, amount)
}

// Lock is a paid mutator transaction binding the contract method 0x0899146b.
//
// Solidity: function lock(bytes32 lockRef, address provider, uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowTransactorSession) Lock(lockRef [32]byte, provider common.Address, amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Lock(&_FacilityEscrow.TransactOpts, lockRef, provider, amount)
}

// SetOperator is a paid mutator transaction binding the contract method 0xb3ab15fb.
//
// Solidity: function setOperator(address newOperator) returns()
func (_FacilityEscrow *FacilityEscrowTransactor) SetOperator(opts *bind.TransactOpts, newOperator common.Address) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "setOperator", newOperator)
}

// SetOperator is a paid mutator transaction binding the contract method 0xb3ab15fb.
//
// Solidity: function setOperator(address newOperator) returns()
func (_FacilityEscrow *FacilityEscrowSession) SetOperator(newOperator common.Address) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.SetOperator(&_FacilityEscrow.TransactOpts, newOperator)
}

// SetOperator is a paid mutator transaction binding the contract method 0xb3ab15fb.
//
// Solidity: function setOperator(address newOperator) returns()
func (_FacilityEscrow *FacilityEscrowTransactorSession) SetOperator(newOperator common.Address) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.SetOperator(&_FacilityEscrow.TransactOpts, newOperator)
}

// SetVenue is a paid mutator transaction binding the contract method 0x140d0f1c.
//
// Solidity: function setVenue(address venue, bool allowed) returns()
func (_FacilityEscrow *FacilityEscrowTransactor) SetVenue(opts *bind.TransactOpts, venue common.Address, allowed bool) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "setVenue", venue, allowed)
}

// SetVenue is a paid mutator transaction binding the contract method 0x140d0f1c.
//
// Solidity: function setVenue(address venue, bool allowed) returns()
func (_FacilityEscrow *FacilityEscrowSession) SetVenue(venue common.Address, allowed bool) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.SetVenue(&_FacilityEscrow.TransactOpts, venue, allowed)
}

// SetVenue is a paid mutator transaction binding the contract method 0x140d0f1c.
//
// Solidity: function setVenue(address venue, bool allowed) returns()
func (_FacilityEscrow *FacilityEscrowTransactorSession) SetVenue(venue common.Address, allowed bool) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.SetVenue(&_FacilityEscrow.TransactOpts, venue, allowed)
}

// SettleFill is a paid mutator transaction binding the contract method 0x6c7bfe8d.
//
// Solidity: function settleFill((bytes32,bytes32,address,bytes32,address,uint256,uint256,uint16) fill) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_FacilityEscrow *FacilityEscrowTransactor) SettleFill(opts *bind.TransactOpts, fill IFacilityEscrowFill) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "settleFill", fill)
}

// SettleFill is a paid mutator transaction binding the contract method 0x6c7bfe8d.
//
// Solidity: function settleFill((bytes32,bytes32,address,bytes32,address,uint256,uint256,uint16) fill) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_FacilityEscrow *FacilityEscrowSession) SettleFill(fill IFacilityEscrowFill) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.SettleFill(&_FacilityEscrow.TransactOpts, fill)
}

// SettleFill is a paid mutator transaction binding the contract method 0x6c7bfe8d.
//
// Solidity: function settleFill((bytes32,bytes32,address,bytes32,address,uint256,uint256,uint16) fill) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_FacilityEscrow *FacilityEscrowTransactorSession) SettleFill(fill IFacilityEscrowFill) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.SettleFill(&_FacilityEscrow.TransactOpts, fill)
}

// Unlock is a paid mutator transaction binding the contract method 0xec9b5b3a.
//
// Solidity: function unlock(bytes32 lockRef) returns(uint256 released)
func (_FacilityEscrow *FacilityEscrowTransactor) Unlock(opts *bind.TransactOpts, lockRef [32]byte) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "unlock", lockRef)
}

// Unlock is a paid mutator transaction binding the contract method 0xec9b5b3a.
//
// Solidity: function unlock(bytes32 lockRef) returns(uint256 released)
func (_FacilityEscrow *FacilityEscrowSession) Unlock(lockRef [32]byte) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Unlock(&_FacilityEscrow.TransactOpts, lockRef)
}

// Unlock is a paid mutator transaction binding the contract method 0xec9b5b3a.
//
// Solidity: function unlock(bytes32 lockRef) returns(uint256 released)
func (_FacilityEscrow *FacilityEscrowTransactorSession) Unlock(lockRef [32]byte) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Unlock(&_FacilityEscrow.TransactOpts, lockRef)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowTransactor) Withdraw(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.contract.Transact(opts, "withdraw", amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowSession) Withdraw(amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Withdraw(&_FacilityEscrow.TransactOpts, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 amount) returns()
func (_FacilityEscrow *FacilityEscrowTransactorSession) Withdraw(amount *big.Int) (*types.Transaction, error) {
	return _FacilityEscrow.Contract.Withdraw(&_FacilityEscrow.TransactOpts, amount)
}

// FacilityEscrowDepositedIterator is returned from FilterDeposited and is used to iterate over the raw logs and unpacked data for Deposited events raised by the FacilityEscrow contract.
type FacilityEscrowDepositedIterator struct {
	Event *FacilityEscrowDeposited // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowDeposited)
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
		it.Event = new(FacilityEscrowDeposited)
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
func (it *FacilityEscrowDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowDeposited represents a Deposited event raised by the FacilityEscrow contract.
type FacilityEscrowDeposited struct {
	Provider common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterDeposited is a free log retrieval operation binding the contract event 0x2da466a7b24304f47e87fa2e1e5a81b9831ce54fec19055ce277ca2f39ba42c4.
//
// Solidity: event Deposited(address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterDeposited(opts *bind.FilterOpts, provider []common.Address) (*FacilityEscrowDepositedIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "Deposited", providerRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowDepositedIterator{contract: _FacilityEscrow.contract, event: "Deposited", logs: logs, sub: sub}, nil
}

// WatchDeposited is a free log subscription operation binding the contract event 0x2da466a7b24304f47e87fa2e1e5a81b9831ce54fec19055ce277ca2f39ba42c4.
//
// Solidity: event Deposited(address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchDeposited(opts *bind.WatchOpts, sink chan<- *FacilityEscrowDeposited, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "Deposited", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowDeposited)
				if err := _FacilityEscrow.contract.UnpackLog(event, "Deposited", log); err != nil {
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

// ParseDeposited is a log parse operation binding the contract event 0x2da466a7b24304f47e87fa2e1e5a81b9831ce54fec19055ce277ca2f39ba42c4.
//
// Solidity: event Deposited(address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseDeposited(log types.Log) (*FacilityEscrowDeposited, error) {
	event := new(FacilityEscrowDeposited)
	if err := _FacilityEscrow.contract.UnpackLog(event, "Deposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FacilityEscrowFillSettledIterator is returned from FilterFillSettled and is used to iterate over the raw logs and unpacked data for FillSettled events raised by the FacilityEscrow contract.
type FacilityEscrowFillSettledIterator struct {
	Event *FacilityEscrowFillSettled // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowFillSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowFillSettled)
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
		it.Event = new(FacilityEscrowFillSettled)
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
func (it *FacilityEscrowFillSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowFillSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowFillSettled represents a FillSettled event raised by the FacilityEscrow contract.
type FacilityEscrowFillSettled struct {
	FillId           [32]byte
	Venue            common.Address
	PositionId       [32]byte
	Provider         common.Address
	CollateralQty    *big.Int
	UsdcPaid         *big.Int
	DebtRepaid       *big.Int
	ExcessToBorrower *big.Int
	BadDebt          *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFillSettled is a free log retrieval operation binding the contract event 0x929581366d443f74fe966dcc48a0e5a9ba91089749b88d8a359fa18785f5fbd0.
//
// Solidity: event FillSettled(bytes32 indexed fillId, address indexed venue, bytes32 positionId, address indexed provider, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterFillSettled(opts *bind.FilterOpts, fillId [][32]byte, venue []common.Address, provider []common.Address) (*FacilityEscrowFillSettledIterator, error) {

	var fillIdRule []interface{}
	for _, fillIdItem := range fillId {
		fillIdRule = append(fillIdRule, fillIdItem)
	}
	var venueRule []interface{}
	for _, venueItem := range venue {
		venueRule = append(venueRule, venueItem)
	}

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "FillSettled", fillIdRule, venueRule, providerRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowFillSettledIterator{contract: _FacilityEscrow.contract, event: "FillSettled", logs: logs, sub: sub}, nil
}

// WatchFillSettled is a free log subscription operation binding the contract event 0x929581366d443f74fe966dcc48a0e5a9ba91089749b88d8a359fa18785f5fbd0.
//
// Solidity: event FillSettled(bytes32 indexed fillId, address indexed venue, bytes32 positionId, address indexed provider, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchFillSettled(opts *bind.WatchOpts, sink chan<- *FacilityEscrowFillSettled, fillId [][32]byte, venue []common.Address, provider []common.Address) (event.Subscription, error) {

	var fillIdRule []interface{}
	for _, fillIdItem := range fillId {
		fillIdRule = append(fillIdRule, fillIdItem)
	}
	var venueRule []interface{}
	for _, venueItem := range venue {
		venueRule = append(venueRule, venueItem)
	}

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "FillSettled", fillIdRule, venueRule, providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowFillSettled)
				if err := _FacilityEscrow.contract.UnpackLog(event, "FillSettled", log); err != nil {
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

// ParseFillSettled is a log parse operation binding the contract event 0x929581366d443f74fe966dcc48a0e5a9ba91089749b88d8a359fa18785f5fbd0.
//
// Solidity: event FillSettled(bytes32 indexed fillId, address indexed venue, bytes32 positionId, address indexed provider, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseFillSettled(log types.Log) (*FacilityEscrowFillSettled, error) {
	event := new(FacilityEscrowFillSettled)
	if err := _FacilityEscrow.contract.UnpackLog(event, "FillSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FacilityEscrowLockedIterator is returned from FilterLocked and is used to iterate over the raw logs and unpacked data for Locked events raised by the FacilityEscrow contract.
type FacilityEscrowLockedIterator struct {
	Event *FacilityEscrowLocked // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowLocked)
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
		it.Event = new(FacilityEscrowLocked)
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
func (it *FacilityEscrowLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowLocked represents a Locked event raised by the FacilityEscrow contract.
type FacilityEscrowLocked struct {
	LockRef  [32]byte
	Provider common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterLocked is a free log retrieval operation binding the contract event 0x515a19a1c83edb8613fd7de44c592958807d317b9d2c72a2b2f582ed9786b833.
//
// Solidity: event Locked(bytes32 indexed lockRef, address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterLocked(opts *bind.FilterOpts, lockRef [][32]byte, provider []common.Address) (*FacilityEscrowLockedIterator, error) {

	var lockRefRule []interface{}
	for _, lockRefItem := range lockRef {
		lockRefRule = append(lockRefRule, lockRefItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "Locked", lockRefRule, providerRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowLockedIterator{contract: _FacilityEscrow.contract, event: "Locked", logs: logs, sub: sub}, nil
}

// WatchLocked is a free log subscription operation binding the contract event 0x515a19a1c83edb8613fd7de44c592958807d317b9d2c72a2b2f582ed9786b833.
//
// Solidity: event Locked(bytes32 indexed lockRef, address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchLocked(opts *bind.WatchOpts, sink chan<- *FacilityEscrowLocked, lockRef [][32]byte, provider []common.Address) (event.Subscription, error) {

	var lockRefRule []interface{}
	for _, lockRefItem := range lockRef {
		lockRefRule = append(lockRefRule, lockRefItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "Locked", lockRefRule, providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowLocked)
				if err := _FacilityEscrow.contract.UnpackLog(event, "Locked", log); err != nil {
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

// ParseLocked is a log parse operation binding the contract event 0x515a19a1c83edb8613fd7de44c592958807d317b9d2c72a2b2f582ed9786b833.
//
// Solidity: event Locked(bytes32 indexed lockRef, address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseLocked(log types.Log) (*FacilityEscrowLocked, error) {
	event := new(FacilityEscrowLocked)
	if err := _FacilityEscrow.contract.UnpackLog(event, "Locked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FacilityEscrowOperatorChangedIterator is returned from FilterOperatorChanged and is used to iterate over the raw logs and unpacked data for OperatorChanged events raised by the FacilityEscrow contract.
type FacilityEscrowOperatorChangedIterator struct {
	Event *FacilityEscrowOperatorChanged // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowOperatorChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowOperatorChanged)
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
		it.Event = new(FacilityEscrowOperatorChanged)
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
func (it *FacilityEscrowOperatorChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowOperatorChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowOperatorChanged represents a OperatorChanged event raised by the FacilityEscrow contract.
type FacilityEscrowOperatorChanged struct {
	PreviousOperator common.Address
	NewOperator      common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterOperatorChanged is a free log retrieval operation binding the contract event 0xd58299b712891143e76310d5e664c4203c940a67db37cf856bdaa3c5c76a802c.
//
// Solidity: event OperatorChanged(address indexed previousOperator, address indexed newOperator)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterOperatorChanged(opts *bind.FilterOpts, previousOperator []common.Address, newOperator []common.Address) (*FacilityEscrowOperatorChangedIterator, error) {

	var previousOperatorRule []interface{}
	for _, previousOperatorItem := range previousOperator {
		previousOperatorRule = append(previousOperatorRule, previousOperatorItem)
	}
	var newOperatorRule []interface{}
	for _, newOperatorItem := range newOperator {
		newOperatorRule = append(newOperatorRule, newOperatorItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "OperatorChanged", previousOperatorRule, newOperatorRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowOperatorChangedIterator{contract: _FacilityEscrow.contract, event: "OperatorChanged", logs: logs, sub: sub}, nil
}

// WatchOperatorChanged is a free log subscription operation binding the contract event 0xd58299b712891143e76310d5e664c4203c940a67db37cf856bdaa3c5c76a802c.
//
// Solidity: event OperatorChanged(address indexed previousOperator, address indexed newOperator)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchOperatorChanged(opts *bind.WatchOpts, sink chan<- *FacilityEscrowOperatorChanged, previousOperator []common.Address, newOperator []common.Address) (event.Subscription, error) {

	var previousOperatorRule []interface{}
	for _, previousOperatorItem := range previousOperator {
		previousOperatorRule = append(previousOperatorRule, previousOperatorItem)
	}
	var newOperatorRule []interface{}
	for _, newOperatorItem := range newOperator {
		newOperatorRule = append(newOperatorRule, newOperatorItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "OperatorChanged", previousOperatorRule, newOperatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowOperatorChanged)
				if err := _FacilityEscrow.contract.UnpackLog(event, "OperatorChanged", log); err != nil {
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

// ParseOperatorChanged is a log parse operation binding the contract event 0xd58299b712891143e76310d5e664c4203c940a67db37cf856bdaa3c5c76a802c.
//
// Solidity: event OperatorChanged(address indexed previousOperator, address indexed newOperator)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseOperatorChanged(log types.Log) (*FacilityEscrowOperatorChanged, error) {
	event := new(FacilityEscrowOperatorChanged)
	if err := _FacilityEscrow.contract.UnpackLog(event, "OperatorChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FacilityEscrowUnlockedIterator is returned from FilterUnlocked and is used to iterate over the raw logs and unpacked data for Unlocked events raised by the FacilityEscrow contract.
type FacilityEscrowUnlockedIterator struct {
	Event *FacilityEscrowUnlocked // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowUnlockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowUnlocked)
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
		it.Event = new(FacilityEscrowUnlocked)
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
func (it *FacilityEscrowUnlockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowUnlockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowUnlocked represents a Unlocked event raised by the FacilityEscrow contract.
type FacilityEscrowUnlocked struct {
	LockRef  [32]byte
	Provider common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterUnlocked is a free log retrieval operation binding the contract event 0xf5561ca90e56855f12004e8905a4a47a9fc395858c8a6cc9762c13df547e1e8f.
//
// Solidity: event Unlocked(bytes32 indexed lockRef, address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterUnlocked(opts *bind.FilterOpts, lockRef [][32]byte, provider []common.Address) (*FacilityEscrowUnlockedIterator, error) {

	var lockRefRule []interface{}
	for _, lockRefItem := range lockRef {
		lockRefRule = append(lockRefRule, lockRefItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "Unlocked", lockRefRule, providerRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowUnlockedIterator{contract: _FacilityEscrow.contract, event: "Unlocked", logs: logs, sub: sub}, nil
}

// WatchUnlocked is a free log subscription operation binding the contract event 0xf5561ca90e56855f12004e8905a4a47a9fc395858c8a6cc9762c13df547e1e8f.
//
// Solidity: event Unlocked(bytes32 indexed lockRef, address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchUnlocked(opts *bind.WatchOpts, sink chan<- *FacilityEscrowUnlocked, lockRef [][32]byte, provider []common.Address) (event.Subscription, error) {

	var lockRefRule []interface{}
	for _, lockRefItem := range lockRef {
		lockRefRule = append(lockRefRule, lockRefItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "Unlocked", lockRefRule, providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowUnlocked)
				if err := _FacilityEscrow.contract.UnpackLog(event, "Unlocked", log); err != nil {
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

// ParseUnlocked is a log parse operation binding the contract event 0xf5561ca90e56855f12004e8905a4a47a9fc395858c8a6cc9762c13df547e1e8f.
//
// Solidity: event Unlocked(bytes32 indexed lockRef, address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseUnlocked(log types.Log) (*FacilityEscrowUnlocked, error) {
	event := new(FacilityEscrowUnlocked)
	if err := _FacilityEscrow.contract.UnpackLog(event, "Unlocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FacilityEscrowVenueSetIterator is returned from FilterVenueSet and is used to iterate over the raw logs and unpacked data for VenueSet events raised by the FacilityEscrow contract.
type FacilityEscrowVenueSetIterator struct {
	Event *FacilityEscrowVenueSet // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowVenueSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowVenueSet)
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
		it.Event = new(FacilityEscrowVenueSet)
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
func (it *FacilityEscrowVenueSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowVenueSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowVenueSet represents a VenueSet event raised by the FacilityEscrow contract.
type FacilityEscrowVenueSet struct {
	Venue   common.Address
	Allowed bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterVenueSet is a free log retrieval operation binding the contract event 0x1fd609a3b2dad45912cf3cf04968f2ae17beffb6e09e64ac4520298206610903.
//
// Solidity: event VenueSet(address indexed venue, bool allowed)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterVenueSet(opts *bind.FilterOpts, venue []common.Address) (*FacilityEscrowVenueSetIterator, error) {

	var venueRule []interface{}
	for _, venueItem := range venue {
		venueRule = append(venueRule, venueItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "VenueSet", venueRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowVenueSetIterator{contract: _FacilityEscrow.contract, event: "VenueSet", logs: logs, sub: sub}, nil
}

// WatchVenueSet is a free log subscription operation binding the contract event 0x1fd609a3b2dad45912cf3cf04968f2ae17beffb6e09e64ac4520298206610903.
//
// Solidity: event VenueSet(address indexed venue, bool allowed)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchVenueSet(opts *bind.WatchOpts, sink chan<- *FacilityEscrowVenueSet, venue []common.Address) (event.Subscription, error) {

	var venueRule []interface{}
	for _, venueItem := range venue {
		venueRule = append(venueRule, venueItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "VenueSet", venueRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowVenueSet)
				if err := _FacilityEscrow.contract.UnpackLog(event, "VenueSet", log); err != nil {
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

// ParseVenueSet is a log parse operation binding the contract event 0x1fd609a3b2dad45912cf3cf04968f2ae17beffb6e09e64ac4520298206610903.
//
// Solidity: event VenueSet(address indexed venue, bool allowed)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseVenueSet(log types.Log) (*FacilityEscrowVenueSet, error) {
	event := new(FacilityEscrowVenueSet)
	if err := _FacilityEscrow.contract.UnpackLog(event, "VenueSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FacilityEscrowWithdrawnIterator is returned from FilterWithdrawn and is used to iterate over the raw logs and unpacked data for Withdrawn events raised by the FacilityEscrow contract.
type FacilityEscrowWithdrawnIterator struct {
	Event *FacilityEscrowWithdrawn // Event containing the contract specifics and raw log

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
func (it *FacilityEscrowWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FacilityEscrowWithdrawn)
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
		it.Event = new(FacilityEscrowWithdrawn)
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
func (it *FacilityEscrowWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FacilityEscrowWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FacilityEscrowWithdrawn represents a Withdrawn event raised by the FacilityEscrow contract.
type FacilityEscrowWithdrawn struct {
	Provider common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdrawn is a free log retrieval operation binding the contract event 0x7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5.
//
// Solidity: event Withdrawn(address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) FilterWithdrawn(opts *bind.FilterOpts, provider []common.Address) (*FacilityEscrowWithdrawnIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.FilterLogs(opts, "Withdrawn", providerRule)
	if err != nil {
		return nil, err
	}
	return &FacilityEscrowWithdrawnIterator{contract: _FacilityEscrow.contract, event: "Withdrawn", logs: logs, sub: sub}, nil
}

// WatchWithdrawn is a free log subscription operation binding the contract event 0x7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5.
//
// Solidity: event Withdrawn(address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) WatchWithdrawn(opts *bind.WatchOpts, sink chan<- *FacilityEscrowWithdrawn, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _FacilityEscrow.contract.WatchLogs(opts, "Withdrawn", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FacilityEscrowWithdrawn)
				if err := _FacilityEscrow.contract.UnpackLog(event, "Withdrawn", log); err != nil {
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

// ParseWithdrawn is a log parse operation binding the contract event 0x7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5.
//
// Solidity: event Withdrawn(address indexed provider, uint256 amount)
func (_FacilityEscrow *FacilityEscrowFilterer) ParseWithdrawn(log types.Log) (*FacilityEscrowWithdrawn, error) {
	event := new(FacilityEscrowWithdrawn)
	if err := _FacilityEscrow.contract.UnpackLog(event, "Withdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
