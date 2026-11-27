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

// IMorphoClosedMarketAdapterMarketParams is an auto generated low-level Go binding around an user-defined struct.
type IMorphoClosedMarketAdapterMarketParams struct {
	LoanToken       common.Address
	CollateralToken common.Address
	Oracle          common.Address
	Irm             common.Address
	Lltv            *big.Int
}

// MorphoClosedMarketAdapterMetaData contains all meta data concerning the MorphoClosedMarketAdapter contract.
var MorphoClosedMarketAdapterMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"morpho_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"phaseOracle_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"facilityEscrow_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"params\",\"type\":\"tuple\",\"internalType\":\"structIMorphoClosedMarketAdapter.MarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"triggerLtv_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxDiscountBps_\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"facilityEscrow\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isBorrowerAuthorized\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ltvOf\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketParams\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structIMorphoClosedMarketAdapter.MarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"maxDiscountBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"morpho\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"oraclePrice\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"phaseOracle\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"settleFill\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"usdcPaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"collateralReceiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"excessToBorrower\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"triggerLtv\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"ClosedMarketFill\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"usdcPaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ltvBefore\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ltvAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FillSettled\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"usdcPaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"excessToBorrower\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"BelowTrigger\",\"inputs\":[{\"name\":\"ltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"triggerLtv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"BorrowerNotAuthorized\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"DiscountAboveCap\",\"inputs\":[{\"name\":\"discountBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"capBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"FillBelowLiquidationPrice\",\"inputs\":[{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"paid\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InsufficientCollateral\",\"inputs\":[{\"name\":\"available\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidConfig\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPositionId\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"MarketNotCreated\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MarketOpen\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotFacilityEscrow\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"TransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"WouldWorsenHealth\",\"inputs\":[{\"name\":\"ltvBefore\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ltvAfter\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}]",
}

// MorphoClosedMarketAdapterABI is the input ABI used to generate the binding from.
// Deprecated: Use MorphoClosedMarketAdapterMetaData.ABI instead.
var MorphoClosedMarketAdapterABI = MorphoClosedMarketAdapterMetaData.ABI

// MorphoClosedMarketAdapter is an auto generated Go binding around an Ethereum contract.
type MorphoClosedMarketAdapter struct {
	MorphoClosedMarketAdapterCaller     // Read-only binding to the contract
	MorphoClosedMarketAdapterTransactor // Write-only binding to the contract
	MorphoClosedMarketAdapterFilterer   // Log filterer for contract events
}

// MorphoClosedMarketAdapterCaller is an auto generated read-only Go binding around an Ethereum contract.
type MorphoClosedMarketAdapterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MorphoClosedMarketAdapterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MorphoClosedMarketAdapterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MorphoClosedMarketAdapterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MorphoClosedMarketAdapterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MorphoClosedMarketAdapterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MorphoClosedMarketAdapterSession struct {
	Contract     *MorphoClosedMarketAdapter // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// MorphoClosedMarketAdapterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MorphoClosedMarketAdapterCallerSession struct {
	Contract *MorphoClosedMarketAdapterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// MorphoClosedMarketAdapterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MorphoClosedMarketAdapterTransactorSession struct {
	Contract     *MorphoClosedMarketAdapterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// MorphoClosedMarketAdapterRaw is an auto generated low-level Go binding around an Ethereum contract.
type MorphoClosedMarketAdapterRaw struct {
	Contract *MorphoClosedMarketAdapter // Generic contract binding to access the raw methods on
}

// MorphoClosedMarketAdapterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MorphoClosedMarketAdapterCallerRaw struct {
	Contract *MorphoClosedMarketAdapterCaller // Generic read-only contract binding to access the raw methods on
}

// MorphoClosedMarketAdapterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MorphoClosedMarketAdapterTransactorRaw struct {
	Contract *MorphoClosedMarketAdapterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMorphoClosedMarketAdapter creates a new instance of MorphoClosedMarketAdapter, bound to a specific deployed contract.
func NewMorphoClosedMarketAdapter(address common.Address, backend bind.ContractBackend) (*MorphoClosedMarketAdapter, error) {
	contract, err := bindMorphoClosedMarketAdapter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MorphoClosedMarketAdapter{MorphoClosedMarketAdapterCaller: MorphoClosedMarketAdapterCaller{contract: contract}, MorphoClosedMarketAdapterTransactor: MorphoClosedMarketAdapterTransactor{contract: contract}, MorphoClosedMarketAdapterFilterer: MorphoClosedMarketAdapterFilterer{contract: contract}}, nil
}

// NewMorphoClosedMarketAdapterCaller creates a new read-only instance of MorphoClosedMarketAdapter, bound to a specific deployed contract.
func NewMorphoClosedMarketAdapterCaller(address common.Address, caller bind.ContractCaller) (*MorphoClosedMarketAdapterCaller, error) {
	contract, err := bindMorphoClosedMarketAdapter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MorphoClosedMarketAdapterCaller{contract: contract}, nil
}

// NewMorphoClosedMarketAdapterTransactor creates a new write-only instance of MorphoClosedMarketAdapter, bound to a specific deployed contract.
func NewMorphoClosedMarketAdapterTransactor(address common.Address, transactor bind.ContractTransactor) (*MorphoClosedMarketAdapterTransactor, error) {
	contract, err := bindMorphoClosedMarketAdapter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MorphoClosedMarketAdapterTransactor{contract: contract}, nil
}

// NewMorphoClosedMarketAdapterFilterer creates a new log filterer instance of MorphoClosedMarketAdapter, bound to a specific deployed contract.
func NewMorphoClosedMarketAdapterFilterer(address common.Address, filterer bind.ContractFilterer) (*MorphoClosedMarketAdapterFilterer, error) {
	contract, err := bindMorphoClosedMarketAdapter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MorphoClosedMarketAdapterFilterer{contract: contract}, nil
}

// bindMorphoClosedMarketAdapter binds a generic wrapper to an already deployed contract.
func bindMorphoClosedMarketAdapter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MorphoClosedMarketAdapterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MorphoClosedMarketAdapter.Contract.MorphoClosedMarketAdapterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.Contract.MorphoClosedMarketAdapterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.Contract.MorphoClosedMarketAdapterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MorphoClosedMarketAdapter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.Contract.contract.Transact(opts, method, params...)
}

// FacilityEscrow is a free data retrieval call binding the contract method 0x0b6a94e7.
//
// Solidity: function facilityEscrow() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) FacilityEscrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "facilityEscrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FacilityEscrow is a free data retrieval call binding the contract method 0x0b6a94e7.
//
// Solidity: function facilityEscrow() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) FacilityEscrow() (common.Address, error) {
	return _MorphoClosedMarketAdapter.Contract.FacilityEscrow(&_MorphoClosedMarketAdapter.CallOpts)
}

// FacilityEscrow is a free data retrieval call binding the contract method 0x0b6a94e7.
//
// Solidity: function facilityEscrow() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) FacilityEscrow() (common.Address, error) {
	return _MorphoClosedMarketAdapter.Contract.FacilityEscrow(&_MorphoClosedMarketAdapter.CallOpts)
}

// IsBorrowerAuthorized is a free data retrieval call binding the contract method 0xc7a61a94.
//
// Solidity: function isBorrowerAuthorized(address borrower) view returns(bool)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) IsBorrowerAuthorized(opts *bind.CallOpts, borrower common.Address) (bool, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "isBorrowerAuthorized", borrower)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBorrowerAuthorized is a free data retrieval call binding the contract method 0xc7a61a94.
//
// Solidity: function isBorrowerAuthorized(address borrower) view returns(bool)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) IsBorrowerAuthorized(borrower common.Address) (bool, error) {
	return _MorphoClosedMarketAdapter.Contract.IsBorrowerAuthorized(&_MorphoClosedMarketAdapter.CallOpts, borrower)
}

// IsBorrowerAuthorized is a free data retrieval call binding the contract method 0xc7a61a94.
//
// Solidity: function isBorrowerAuthorized(address borrower) view returns(bool)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) IsBorrowerAuthorized(borrower common.Address) (bool, error) {
	return _MorphoClosedMarketAdapter.Contract.IsBorrowerAuthorized(&_MorphoClosedMarketAdapter.CallOpts, borrower)
}

// LtvOf is a free data retrieval call binding the contract method 0x6d871443.
//
// Solidity: function ltvOf(address borrower) view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) LtvOf(opts *bind.CallOpts, borrower common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "ltvOf", borrower)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LtvOf is a free data retrieval call binding the contract method 0x6d871443.
//
// Solidity: function ltvOf(address borrower) view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) LtvOf(borrower common.Address) (*big.Int, error) {
	return _MorphoClosedMarketAdapter.Contract.LtvOf(&_MorphoClosedMarketAdapter.CallOpts, borrower)
}

// LtvOf is a free data retrieval call binding the contract method 0x6d871443.
//
// Solidity: function ltvOf(address borrower) view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) LtvOf(borrower common.Address) (*big.Int, error) {
	return _MorphoClosedMarketAdapter.Contract.LtvOf(&_MorphoClosedMarketAdapter.CallOpts, borrower)
}

// MarketId is a free data retrieval call binding the contract method 0x6ed71ede.
//
// Solidity: function marketId() view returns(bytes32)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) MarketId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "marketId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MarketId is a free data retrieval call binding the contract method 0x6ed71ede.
//
// Solidity: function marketId() view returns(bytes32)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) MarketId() ([32]byte, error) {
	return _MorphoClosedMarketAdapter.Contract.MarketId(&_MorphoClosedMarketAdapter.CallOpts)
}

// MarketId is a free data retrieval call binding the contract method 0x6ed71ede.
//
// Solidity: function marketId() view returns(bytes32)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) MarketId() ([32]byte, error) {
	return _MorphoClosedMarketAdapter.Contract.MarketId(&_MorphoClosedMarketAdapter.CallOpts)
}

// MarketParams is a free data retrieval call binding the contract method 0x7b9e68f2.
//
// Solidity: function marketParams() view returns((address,address,address,address,uint256))
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) MarketParams(opts *bind.CallOpts) (IMorphoClosedMarketAdapterMarketParams, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "marketParams")

	if err != nil {
		return *new(IMorphoClosedMarketAdapterMarketParams), err
	}

	out0 := *abi.ConvertType(out[0], new(IMorphoClosedMarketAdapterMarketParams)).(*IMorphoClosedMarketAdapterMarketParams)

	return out0, err

}

// MarketParams is a free data retrieval call binding the contract method 0x7b9e68f2.
//
// Solidity: function marketParams() view returns((address,address,address,address,uint256))
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) MarketParams() (IMorphoClosedMarketAdapterMarketParams, error) {
	return _MorphoClosedMarketAdapter.Contract.MarketParams(&_MorphoClosedMarketAdapter.CallOpts)
}

// MarketParams is a free data retrieval call binding the contract method 0x7b9e68f2.
//
// Solidity: function marketParams() view returns((address,address,address,address,uint256))
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) MarketParams() (IMorphoClosedMarketAdapterMarketParams, error) {
	return _MorphoClosedMarketAdapter.Contract.MarketParams(&_MorphoClosedMarketAdapter.CallOpts)
}

// MaxDiscountBps is a free data retrieval call binding the contract method 0x301cf97e.
//
// Solidity: function maxDiscountBps() view returns(uint16)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) MaxDiscountBps(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "maxDiscountBps")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// MaxDiscountBps is a free data retrieval call binding the contract method 0x301cf97e.
//
// Solidity: function maxDiscountBps() view returns(uint16)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) MaxDiscountBps() (uint16, error) {
	return _MorphoClosedMarketAdapter.Contract.MaxDiscountBps(&_MorphoClosedMarketAdapter.CallOpts)
}

// MaxDiscountBps is a free data retrieval call binding the contract method 0x301cf97e.
//
// Solidity: function maxDiscountBps() view returns(uint16)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) MaxDiscountBps() (uint16, error) {
	return _MorphoClosedMarketAdapter.Contract.MaxDiscountBps(&_MorphoClosedMarketAdapter.CallOpts)
}

// Morpho is a free data retrieval call binding the contract method 0xd8fbc833.
//
// Solidity: function morpho() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) Morpho(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "morpho")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Morpho is a free data retrieval call binding the contract method 0xd8fbc833.
//
// Solidity: function morpho() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) Morpho() (common.Address, error) {
	return _MorphoClosedMarketAdapter.Contract.Morpho(&_MorphoClosedMarketAdapter.CallOpts)
}

// Morpho is a free data retrieval call binding the contract method 0xd8fbc833.
//
// Solidity: function morpho() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) Morpho() (common.Address, error) {
	return _MorphoClosedMarketAdapter.Contract.Morpho(&_MorphoClosedMarketAdapter.CallOpts)
}

// OraclePrice is a free data retrieval call binding the contract method 0x668aa824.
//
// Solidity: function oraclePrice() view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) OraclePrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "oraclePrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OraclePrice is a free data retrieval call binding the contract method 0x668aa824.
//
// Solidity: function oraclePrice() view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) OraclePrice() (*big.Int, error) {
	return _MorphoClosedMarketAdapter.Contract.OraclePrice(&_MorphoClosedMarketAdapter.CallOpts)
}

// OraclePrice is a free data retrieval call binding the contract method 0x668aa824.
//
// Solidity: function oraclePrice() view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) OraclePrice() (*big.Int, error) {
	return _MorphoClosedMarketAdapter.Contract.OraclePrice(&_MorphoClosedMarketAdapter.CallOpts)
}

// PhaseOracle is a free data retrieval call binding the contract method 0x48245e57.
//
// Solidity: function phaseOracle() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) PhaseOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "phaseOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PhaseOracle is a free data retrieval call binding the contract method 0x48245e57.
//
// Solidity: function phaseOracle() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) PhaseOracle() (common.Address, error) {
	return _MorphoClosedMarketAdapter.Contract.PhaseOracle(&_MorphoClosedMarketAdapter.CallOpts)
}

// PhaseOracle is a free data retrieval call binding the contract method 0x48245e57.
//
// Solidity: function phaseOracle() view returns(address)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) PhaseOracle() (common.Address, error) {
	return _MorphoClosedMarketAdapter.Contract.PhaseOracle(&_MorphoClosedMarketAdapter.CallOpts)
}

// TriggerLtv is a free data retrieval call binding the contract method 0x646b5fec.
//
// Solidity: function triggerLtv() view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCaller) TriggerLtv(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MorphoClosedMarketAdapter.contract.Call(opts, &out, "triggerLtv")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TriggerLtv is a free data retrieval call binding the contract method 0x646b5fec.
//
// Solidity: function triggerLtv() view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) TriggerLtv() (*big.Int, error) {
	return _MorphoClosedMarketAdapter.Contract.TriggerLtv(&_MorphoClosedMarketAdapter.CallOpts)
}

// TriggerLtv is a free data retrieval call binding the contract method 0x646b5fec.
//
// Solidity: function triggerLtv() view returns(uint256)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterCallerSession) TriggerLtv() (*big.Int, error) {
	return _MorphoClosedMarketAdapter.Contract.TriggerLtv(&_MorphoClosedMarketAdapter.CallOpts)
}

// SettleFill is a paid mutator transaction binding the contract method 0x18d74517.
//
// Solidity: function settleFill(bytes32 positionId, uint256 collateralQty, uint256 usdcPaid, address collateralReceiver) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterTransactor) SettleFill(opts *bind.TransactOpts, positionId [32]byte, collateralQty *big.Int, usdcPaid *big.Int, collateralReceiver common.Address) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.contract.Transact(opts, "settleFill", positionId, collateralQty, usdcPaid, collateralReceiver)
}

// SettleFill is a paid mutator transaction binding the contract method 0x18d74517.
//
// Solidity: function settleFill(bytes32 positionId, uint256 collateralQty, uint256 usdcPaid, address collateralReceiver) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterSession) SettleFill(positionId [32]byte, collateralQty *big.Int, usdcPaid *big.Int, collateralReceiver common.Address) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.Contract.SettleFill(&_MorphoClosedMarketAdapter.TransactOpts, positionId, collateralQty, usdcPaid, collateralReceiver)
}

// SettleFill is a paid mutator transaction binding the contract method 0x18d74517.
//
// Solidity: function settleFill(bytes32 positionId, uint256 collateralQty, uint256 usdcPaid, address collateralReceiver) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterTransactorSession) SettleFill(positionId [32]byte, collateralQty *big.Int, usdcPaid *big.Int, collateralReceiver common.Address) (*types.Transaction, error) {
	return _MorphoClosedMarketAdapter.Contract.SettleFill(&_MorphoClosedMarketAdapter.TransactOpts, positionId, collateralQty, usdcPaid, collateralReceiver)
}

// MorphoClosedMarketAdapterClosedMarketFillIterator is returned from FilterClosedMarketFill and is used to iterate over the raw logs and unpacked data for ClosedMarketFill events raised by the MorphoClosedMarketAdapter contract.
type MorphoClosedMarketAdapterClosedMarketFillIterator struct {
	Event *MorphoClosedMarketAdapterClosedMarketFill // Event containing the contract specifics and raw log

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
func (it *MorphoClosedMarketAdapterClosedMarketFillIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoClosedMarketAdapterClosedMarketFill)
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
		it.Event = new(MorphoClosedMarketAdapterClosedMarketFill)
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
func (it *MorphoClosedMarketAdapterClosedMarketFillIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoClosedMarketAdapterClosedMarketFillIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoClosedMarketAdapterClosedMarketFill represents a ClosedMarketFill event raised by the MorphoClosedMarketAdapter contract.
type MorphoClosedMarketAdapterClosedMarketFill struct {
	Borrower      common.Address
	Receiver      common.Address
	CollateralQty *big.Int
	UsdcPaid      *big.Int
	DebtRepaid    *big.Int
	LtvBefore     *big.Int
	LtvAfter      *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterClosedMarketFill is a free log retrieval operation binding the contract event 0xafa42979f42928cf785f0cd1f74f6390592a5182c92f39411320d4a0506a809a.
//
// Solidity: event ClosedMarketFill(address indexed borrower, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 ltvBefore, uint256 ltvAfter)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterFilterer) FilterClosedMarketFill(opts *bind.FilterOpts, borrower []common.Address, receiver []common.Address) (*MorphoClosedMarketAdapterClosedMarketFillIterator, error) {

	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _MorphoClosedMarketAdapter.contract.FilterLogs(opts, "ClosedMarketFill", borrowerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &MorphoClosedMarketAdapterClosedMarketFillIterator{contract: _MorphoClosedMarketAdapter.contract, event: "ClosedMarketFill", logs: logs, sub: sub}, nil
}

// WatchClosedMarketFill is a free log subscription operation binding the contract event 0xafa42979f42928cf785f0cd1f74f6390592a5182c92f39411320d4a0506a809a.
//
// Solidity: event ClosedMarketFill(address indexed borrower, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 ltvBefore, uint256 ltvAfter)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterFilterer) WatchClosedMarketFill(opts *bind.WatchOpts, sink chan<- *MorphoClosedMarketAdapterClosedMarketFill, borrower []common.Address, receiver []common.Address) (event.Subscription, error) {

	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _MorphoClosedMarketAdapter.contract.WatchLogs(opts, "ClosedMarketFill", borrowerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoClosedMarketAdapterClosedMarketFill)
				if err := _MorphoClosedMarketAdapter.contract.UnpackLog(event, "ClosedMarketFill", log); err != nil {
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

// ParseClosedMarketFill is a log parse operation binding the contract event 0xafa42979f42928cf785f0cd1f74f6390592a5182c92f39411320d4a0506a809a.
//
// Solidity: event ClosedMarketFill(address indexed borrower, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 ltvBefore, uint256 ltvAfter)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterFilterer) ParseClosedMarketFill(log types.Log) (*MorphoClosedMarketAdapterClosedMarketFill, error) {
	event := new(MorphoClosedMarketAdapterClosedMarketFill)
	if err := _MorphoClosedMarketAdapter.contract.UnpackLog(event, "ClosedMarketFill", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoClosedMarketAdapterFillSettledIterator is returned from FilterFillSettled and is used to iterate over the raw logs and unpacked data for FillSettled events raised by the MorphoClosedMarketAdapter contract.
type MorphoClosedMarketAdapterFillSettledIterator struct {
	Event *MorphoClosedMarketAdapterFillSettled // Event containing the contract specifics and raw log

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
func (it *MorphoClosedMarketAdapterFillSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoClosedMarketAdapterFillSettled)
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
		it.Event = new(MorphoClosedMarketAdapterFillSettled)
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
func (it *MorphoClosedMarketAdapterFillSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoClosedMarketAdapterFillSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoClosedMarketAdapterFillSettled represents a FillSettled event raised by the MorphoClosedMarketAdapter contract.
type MorphoClosedMarketAdapterFillSettled struct {
	PositionId       [32]byte
	Receiver         common.Address
	CollateralQty    *big.Int
	UsdcPaid         *big.Int
	DebtRepaid       *big.Int
	ExcessToBorrower *big.Int
	BadDebt          *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFillSettled is a free log retrieval operation binding the contract event 0xa976f36485a90b58bcbc438931ac54ad8f8d58a5e3b34cd4606361e2c58ff047.
//
// Solidity: event FillSettled(bytes32 indexed positionId, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterFilterer) FilterFillSettled(opts *bind.FilterOpts, positionId [][32]byte, receiver []common.Address) (*MorphoClosedMarketAdapterFillSettledIterator, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _MorphoClosedMarketAdapter.contract.FilterLogs(opts, "FillSettled", positionIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &MorphoClosedMarketAdapterFillSettledIterator{contract: _MorphoClosedMarketAdapter.contract, event: "FillSettled", logs: logs, sub: sub}, nil
}

// WatchFillSettled is a free log subscription operation binding the contract event 0xa976f36485a90b58bcbc438931ac54ad8f8d58a5e3b34cd4606361e2c58ff047.
//
// Solidity: event FillSettled(bytes32 indexed positionId, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterFilterer) WatchFillSettled(opts *bind.WatchOpts, sink chan<- *MorphoClosedMarketAdapterFillSettled, positionId [][32]byte, receiver []common.Address) (event.Subscription, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _MorphoClosedMarketAdapter.contract.WatchLogs(opts, "FillSettled", positionIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoClosedMarketAdapterFillSettled)
				if err := _MorphoClosedMarketAdapter.contract.UnpackLog(event, "FillSettled", log); err != nil {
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

// ParseFillSettled is a log parse operation binding the contract event 0xa976f36485a90b58bcbc438931ac54ad8f8d58a5e3b34cd4606361e2c58ff047.
//
// Solidity: event FillSettled(bytes32 indexed positionId, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_MorphoClosedMarketAdapter *MorphoClosedMarketAdapterFilterer) ParseFillSettled(log types.Log) (*MorphoClosedMarketAdapterFillSettled, error) {
	event := new(MorphoClosedMarketAdapterFillSettled)
	if err := _MorphoClosedMarketAdapter.contract.UnpackLog(event, "FillSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
