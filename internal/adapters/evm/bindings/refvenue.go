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

// IRefVenuePosition is an auto generated low-level Go binding around an user-defined struct.
type IRefVenuePosition struct {
	BorrowShares *big.Int
	Collateral   *big.Int
}

// RefVenueMetaData contains all meta data concerning the RefVenue contract.
var RefVenueMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"loanToken_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltvBase_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lltvBoost_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minCoverageBps_\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"oracle_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"phaseOracle_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"operator_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"facilityEscrow_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"borrow\",\"inputs\":[{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"clearQueued\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"collateralToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"facilityEscrow\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isHealthy\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isQueued\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"liquidate\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"seizedCollateral\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"repaidAssets\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"lltv\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lltvBase\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lltvBoost\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"loanToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"markQueued\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"validUntil\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"minCoverageBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"operator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"oraclePrice\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"phaseOracle\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"position\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structIRefVenue.Position\",\"components\":[{\"name\":\"borrowShares\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"collateral\",\"type\":\"uint128\",\"internalType\":\"uint128\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"queuedUntil\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"repay\",\"inputs\":[{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"assetsRepaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"sharesRepaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"settleFill\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"usdcPaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"collateralReceiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"excessToBorrower\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supply\",\"inputs\":[{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supplyCollateral\",\"inputs\":[{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supplyShares\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalBorrow\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawCollateral\",\"inputs\":[{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"BadDebtRecognized\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Borrowed\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CollateralSupplied\",\"inputs\":[{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CollateralWithdrawn\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Cured\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FillSettled\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"collateralQty\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"usdcPaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"debtRepaid\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"excessToBorrower\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"badDebt\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Liquidated\",\"inputs\":[{\"name\":\"borrower\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"liquidator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"seizedCollateral\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"repaidAssets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QueueCleared\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QueuedMarked\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"validUntil\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Repaid\",\"inputs\":[{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Supplied\",\"inputs\":[{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdrawn\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"BorrowAboveGatedLltv\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"HealthCheckFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InconsistentInput\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientCollateral\",\"inputs\":[{\"name\":\"available\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InsufficientLiquidity\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"LiquidationBlocked\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotFacilityEscrow\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotOperator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Overflow\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PositionQueued\",\"inputs\":[{\"name\":\"positionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"TransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UsdcNotDelivered\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ValidUntilNotInFuture\",\"inputs\":[{\"name\":\"validUntil\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]}]",
}

// RefVenueABI is the input ABI used to generate the binding from.
// Deprecated: Use RefVenueMetaData.ABI instead.
var RefVenueABI = RefVenueMetaData.ABI

// RefVenue is an auto generated Go binding around an Ethereum contract.
type RefVenue struct {
	RefVenueCaller     // Read-only binding to the contract
	RefVenueTransactor // Write-only binding to the contract
	RefVenueFilterer   // Log filterer for contract events
}

// RefVenueCaller is an auto generated read-only Go binding around an Ethereum contract.
type RefVenueCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RefVenueTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RefVenueTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RefVenueFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RefVenueFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RefVenueSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RefVenueSession struct {
	Contract     *RefVenue         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RefVenueCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RefVenueCallerSession struct {
	Contract *RefVenueCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// RefVenueTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RefVenueTransactorSession struct {
	Contract     *RefVenueTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// RefVenueRaw is an auto generated low-level Go binding around an Ethereum contract.
type RefVenueRaw struct {
	Contract *RefVenue // Generic contract binding to access the raw methods on
}

// RefVenueCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RefVenueCallerRaw struct {
	Contract *RefVenueCaller // Generic read-only contract binding to access the raw methods on
}

// RefVenueTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RefVenueTransactorRaw struct {
	Contract *RefVenueTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRefVenue creates a new instance of RefVenue, bound to a specific deployed contract.
func NewRefVenue(address common.Address, backend bind.ContractBackend) (*RefVenue, error) {
	contract, err := bindRefVenue(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RefVenue{RefVenueCaller: RefVenueCaller{contract: contract}, RefVenueTransactor: RefVenueTransactor{contract: contract}, RefVenueFilterer: RefVenueFilterer{contract: contract}}, nil
}

// NewRefVenueCaller creates a new read-only instance of RefVenue, bound to a specific deployed contract.
func NewRefVenueCaller(address common.Address, caller bind.ContractCaller) (*RefVenueCaller, error) {
	contract, err := bindRefVenue(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RefVenueCaller{contract: contract}, nil
}

// NewRefVenueTransactor creates a new write-only instance of RefVenue, bound to a specific deployed contract.
func NewRefVenueTransactor(address common.Address, transactor bind.ContractTransactor) (*RefVenueTransactor, error) {
	contract, err := bindRefVenue(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RefVenueTransactor{contract: contract}, nil
}

// NewRefVenueFilterer creates a new log filterer instance of RefVenue, bound to a specific deployed contract.
func NewRefVenueFilterer(address common.Address, filterer bind.ContractFilterer) (*RefVenueFilterer, error) {
	contract, err := bindRefVenue(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RefVenueFilterer{contract: contract}, nil
}

// bindRefVenue binds a generic wrapper to an already deployed contract.
func bindRefVenue(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RefVenueMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RefVenue *RefVenueRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RefVenue.Contract.RefVenueCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RefVenue *RefVenueRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RefVenue.Contract.RefVenueTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RefVenue *RefVenueRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RefVenue.Contract.RefVenueTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RefVenue *RefVenueCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RefVenue.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RefVenue *RefVenueTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RefVenue.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RefVenue *RefVenueTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RefVenue.Contract.contract.Transact(opts, method, params...)
}

// CollateralToken is a free data retrieval call binding the contract method 0xb2016bd4.
//
// Solidity: function collateralToken() view returns(address)
func (_RefVenue *RefVenueCaller) CollateralToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "collateralToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CollateralToken is a free data retrieval call binding the contract method 0xb2016bd4.
//
// Solidity: function collateralToken() view returns(address)
func (_RefVenue *RefVenueSession) CollateralToken() (common.Address, error) {
	return _RefVenue.Contract.CollateralToken(&_RefVenue.CallOpts)
}

// CollateralToken is a free data retrieval call binding the contract method 0xb2016bd4.
//
// Solidity: function collateralToken() view returns(address)
func (_RefVenue *RefVenueCallerSession) CollateralToken() (common.Address, error) {
	return _RefVenue.Contract.CollateralToken(&_RefVenue.CallOpts)
}

// FacilityEscrow is a free data retrieval call binding the contract method 0x0b6a94e7.
//
// Solidity: function facilityEscrow() view returns(address)
func (_RefVenue *RefVenueCaller) FacilityEscrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "facilityEscrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FacilityEscrow is a free data retrieval call binding the contract method 0x0b6a94e7.
//
// Solidity: function facilityEscrow() view returns(address)
func (_RefVenue *RefVenueSession) FacilityEscrow() (common.Address, error) {
	return _RefVenue.Contract.FacilityEscrow(&_RefVenue.CallOpts)
}

// FacilityEscrow is a free data retrieval call binding the contract method 0x0b6a94e7.
//
// Solidity: function facilityEscrow() view returns(address)
func (_RefVenue *RefVenueCallerSession) FacilityEscrow() (common.Address, error) {
	return _RefVenue.Contract.FacilityEscrow(&_RefVenue.CallOpts)
}

// IsHealthy is a free data retrieval call binding the contract method 0xd4d9bc68.
//
// Solidity: function isHealthy(address borrower) view returns(bool)
func (_RefVenue *RefVenueCaller) IsHealthy(opts *bind.CallOpts, borrower common.Address) (bool, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "isHealthy", borrower)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsHealthy is a free data retrieval call binding the contract method 0xd4d9bc68.
//
// Solidity: function isHealthy(address borrower) view returns(bool)
func (_RefVenue *RefVenueSession) IsHealthy(borrower common.Address) (bool, error) {
	return _RefVenue.Contract.IsHealthy(&_RefVenue.CallOpts, borrower)
}

// IsHealthy is a free data retrieval call binding the contract method 0xd4d9bc68.
//
// Solidity: function isHealthy(address borrower) view returns(bool)
func (_RefVenue *RefVenueCallerSession) IsHealthy(borrower common.Address) (bool, error) {
	return _RefVenue.Contract.IsHealthy(&_RefVenue.CallOpts, borrower)
}

// IsQueued is a free data retrieval call binding the contract method 0x0dc051f8.
//
// Solidity: function isQueued(bytes32 positionId) view returns(bool)
func (_RefVenue *RefVenueCaller) IsQueued(opts *bind.CallOpts, positionId [32]byte) (bool, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "isQueued", positionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsQueued is a free data retrieval call binding the contract method 0x0dc051f8.
//
// Solidity: function isQueued(bytes32 positionId) view returns(bool)
func (_RefVenue *RefVenueSession) IsQueued(positionId [32]byte) (bool, error) {
	return _RefVenue.Contract.IsQueued(&_RefVenue.CallOpts, positionId)
}

// IsQueued is a free data retrieval call binding the contract method 0x0dc051f8.
//
// Solidity: function isQueued(bytes32 positionId) view returns(bool)
func (_RefVenue *RefVenueCallerSession) IsQueued(positionId [32]byte) (bool, error) {
	return _RefVenue.Contract.IsQueued(&_RefVenue.CallOpts, positionId)
}

// Lltv is a free data retrieval call binding the contract method 0x217b7ffe.
//
// Solidity: function lltv() view returns(uint256)
func (_RefVenue *RefVenueCaller) Lltv(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "lltv")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Lltv is a free data retrieval call binding the contract method 0x217b7ffe.
//
// Solidity: function lltv() view returns(uint256)
func (_RefVenue *RefVenueSession) Lltv() (*big.Int, error) {
	return _RefVenue.Contract.Lltv(&_RefVenue.CallOpts)
}

// Lltv is a free data retrieval call binding the contract method 0x217b7ffe.
//
// Solidity: function lltv() view returns(uint256)
func (_RefVenue *RefVenueCallerSession) Lltv() (*big.Int, error) {
	return _RefVenue.Contract.Lltv(&_RefVenue.CallOpts)
}

// LltvBase is a free data retrieval call binding the contract method 0x4be3e5f5.
//
// Solidity: function lltvBase() view returns(uint256)
func (_RefVenue *RefVenueCaller) LltvBase(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "lltvBase")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LltvBase is a free data retrieval call binding the contract method 0x4be3e5f5.
//
// Solidity: function lltvBase() view returns(uint256)
func (_RefVenue *RefVenueSession) LltvBase() (*big.Int, error) {
	return _RefVenue.Contract.LltvBase(&_RefVenue.CallOpts)
}

// LltvBase is a free data retrieval call binding the contract method 0x4be3e5f5.
//
// Solidity: function lltvBase() view returns(uint256)
func (_RefVenue *RefVenueCallerSession) LltvBase() (*big.Int, error) {
	return _RefVenue.Contract.LltvBase(&_RefVenue.CallOpts)
}

// LltvBoost is a free data retrieval call binding the contract method 0x14e95006.
//
// Solidity: function lltvBoost() view returns(uint256)
func (_RefVenue *RefVenueCaller) LltvBoost(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "lltvBoost")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LltvBoost is a free data retrieval call binding the contract method 0x14e95006.
//
// Solidity: function lltvBoost() view returns(uint256)
func (_RefVenue *RefVenueSession) LltvBoost() (*big.Int, error) {
	return _RefVenue.Contract.LltvBoost(&_RefVenue.CallOpts)
}

// LltvBoost is a free data retrieval call binding the contract method 0x14e95006.
//
// Solidity: function lltvBoost() view returns(uint256)
func (_RefVenue *RefVenueCallerSession) LltvBoost() (*big.Int, error) {
	return _RefVenue.Contract.LltvBoost(&_RefVenue.CallOpts)
}

// LoanToken is a free data retrieval call binding the contract method 0x06d37817.
//
// Solidity: function loanToken() view returns(address)
func (_RefVenue *RefVenueCaller) LoanToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "loanToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LoanToken is a free data retrieval call binding the contract method 0x06d37817.
//
// Solidity: function loanToken() view returns(address)
func (_RefVenue *RefVenueSession) LoanToken() (common.Address, error) {
	return _RefVenue.Contract.LoanToken(&_RefVenue.CallOpts)
}

// LoanToken is a free data retrieval call binding the contract method 0x06d37817.
//
// Solidity: function loanToken() view returns(address)
func (_RefVenue *RefVenueCallerSession) LoanToken() (common.Address, error) {
	return _RefVenue.Contract.LoanToken(&_RefVenue.CallOpts)
}

// MinCoverageBps is a free data retrieval call binding the contract method 0x8cf83064.
//
// Solidity: function minCoverageBps() view returns(uint32)
func (_RefVenue *RefVenueCaller) MinCoverageBps(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "minCoverageBps")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MinCoverageBps is a free data retrieval call binding the contract method 0x8cf83064.
//
// Solidity: function minCoverageBps() view returns(uint32)
func (_RefVenue *RefVenueSession) MinCoverageBps() (uint32, error) {
	return _RefVenue.Contract.MinCoverageBps(&_RefVenue.CallOpts)
}

// MinCoverageBps is a free data retrieval call binding the contract method 0x8cf83064.
//
// Solidity: function minCoverageBps() view returns(uint32)
func (_RefVenue *RefVenueCallerSession) MinCoverageBps() (uint32, error) {
	return _RefVenue.Contract.MinCoverageBps(&_RefVenue.CallOpts)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_RefVenue *RefVenueCaller) Operator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "operator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_RefVenue *RefVenueSession) Operator() (common.Address, error) {
	return _RefVenue.Contract.Operator(&_RefVenue.CallOpts)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_RefVenue *RefVenueCallerSession) Operator() (common.Address, error) {
	return _RefVenue.Contract.Operator(&_RefVenue.CallOpts)
}

// OraclePrice is a free data retrieval call binding the contract method 0x668aa824.
//
// Solidity: function oraclePrice() view returns(uint256)
func (_RefVenue *RefVenueCaller) OraclePrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "oraclePrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OraclePrice is a free data retrieval call binding the contract method 0x668aa824.
//
// Solidity: function oraclePrice() view returns(uint256)
func (_RefVenue *RefVenueSession) OraclePrice() (*big.Int, error) {
	return _RefVenue.Contract.OraclePrice(&_RefVenue.CallOpts)
}

// OraclePrice is a free data retrieval call binding the contract method 0x668aa824.
//
// Solidity: function oraclePrice() view returns(uint256)
func (_RefVenue *RefVenueCallerSession) OraclePrice() (*big.Int, error) {
	return _RefVenue.Contract.OraclePrice(&_RefVenue.CallOpts)
}

// PhaseOracle is a free data retrieval call binding the contract method 0x48245e57.
//
// Solidity: function phaseOracle() view returns(address)
func (_RefVenue *RefVenueCaller) PhaseOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "phaseOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PhaseOracle is a free data retrieval call binding the contract method 0x48245e57.
//
// Solidity: function phaseOracle() view returns(address)
func (_RefVenue *RefVenueSession) PhaseOracle() (common.Address, error) {
	return _RefVenue.Contract.PhaseOracle(&_RefVenue.CallOpts)
}

// PhaseOracle is a free data retrieval call binding the contract method 0x48245e57.
//
// Solidity: function phaseOracle() view returns(address)
func (_RefVenue *RefVenueCallerSession) PhaseOracle() (common.Address, error) {
	return _RefVenue.Contract.PhaseOracle(&_RefVenue.CallOpts)
}

// Position is a free data retrieval call binding the contract method 0xb7648fb9.
//
// Solidity: function position(address borrower) view returns((uint128,uint128))
func (_RefVenue *RefVenueCaller) Position(opts *bind.CallOpts, borrower common.Address) (IRefVenuePosition, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "position", borrower)

	if err != nil {
		return *new(IRefVenuePosition), err
	}

	out0 := *abi.ConvertType(out[0], new(IRefVenuePosition)).(*IRefVenuePosition)

	return out0, err

}

// Position is a free data retrieval call binding the contract method 0xb7648fb9.
//
// Solidity: function position(address borrower) view returns((uint128,uint128))
func (_RefVenue *RefVenueSession) Position(borrower common.Address) (IRefVenuePosition, error) {
	return _RefVenue.Contract.Position(&_RefVenue.CallOpts, borrower)
}

// Position is a free data retrieval call binding the contract method 0xb7648fb9.
//
// Solidity: function position(address borrower) view returns((uint128,uint128))
func (_RefVenue *RefVenueCallerSession) Position(borrower common.Address) (IRefVenuePosition, error) {
	return _RefVenue.Contract.Position(&_RefVenue.CallOpts, borrower)
}

// QueuedUntil is a free data retrieval call binding the contract method 0x3236a0c8.
//
// Solidity: function queuedUntil(bytes32 positionId) view returns(uint64)
func (_RefVenue *RefVenueCaller) QueuedUntil(opts *bind.CallOpts, positionId [32]byte) (uint64, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "queuedUntil", positionId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// QueuedUntil is a free data retrieval call binding the contract method 0x3236a0c8.
//
// Solidity: function queuedUntil(bytes32 positionId) view returns(uint64)
func (_RefVenue *RefVenueSession) QueuedUntil(positionId [32]byte) (uint64, error) {
	return _RefVenue.Contract.QueuedUntil(&_RefVenue.CallOpts, positionId)
}

// QueuedUntil is a free data retrieval call binding the contract method 0x3236a0c8.
//
// Solidity: function queuedUntil(bytes32 positionId) view returns(uint64)
func (_RefVenue *RefVenueCallerSession) QueuedUntil(positionId [32]byte) (uint64, error) {
	return _RefVenue.Contract.QueuedUntil(&_RefVenue.CallOpts, positionId)
}

// SupplyShares is a free data retrieval call binding the contract method 0xe589253c.
//
// Solidity: function supplyShares(address ) view returns(uint256)
func (_RefVenue *RefVenueCaller) SupplyShares(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "supplyShares", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SupplyShares is a free data retrieval call binding the contract method 0xe589253c.
//
// Solidity: function supplyShares(address ) view returns(uint256)
func (_RefVenue *RefVenueSession) SupplyShares(arg0 common.Address) (*big.Int, error) {
	return _RefVenue.Contract.SupplyShares(&_RefVenue.CallOpts, arg0)
}

// SupplyShares is a free data retrieval call binding the contract method 0xe589253c.
//
// Solidity: function supplyShares(address ) view returns(uint256)
func (_RefVenue *RefVenueCallerSession) SupplyShares(arg0 common.Address) (*big.Int, error) {
	return _RefVenue.Contract.SupplyShares(&_RefVenue.CallOpts, arg0)
}

// TotalBorrow is a free data retrieval call binding the contract method 0x8285ef40.
//
// Solidity: function totalBorrow() view returns(uint256, uint256)
func (_RefVenue *RefVenueCaller) TotalBorrow(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "totalBorrow")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// TotalBorrow is a free data retrieval call binding the contract method 0x8285ef40.
//
// Solidity: function totalBorrow() view returns(uint256, uint256)
func (_RefVenue *RefVenueSession) TotalBorrow() (*big.Int, *big.Int, error) {
	return _RefVenue.Contract.TotalBorrow(&_RefVenue.CallOpts)
}

// TotalBorrow is a free data retrieval call binding the contract method 0x8285ef40.
//
// Solidity: function totalBorrow() view returns(uint256, uint256)
func (_RefVenue *RefVenueCallerSession) TotalBorrow() (*big.Int, *big.Int, error) {
	return _RefVenue.Contract.TotalBorrow(&_RefVenue.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256, uint256)
func (_RefVenue *RefVenueCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _RefVenue.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256, uint256)
func (_RefVenue *RefVenueSession) TotalSupply() (*big.Int, *big.Int, error) {
	return _RefVenue.Contract.TotalSupply(&_RefVenue.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256, uint256)
func (_RefVenue *RefVenueCallerSession) TotalSupply() (*big.Int, *big.Int, error) {
	return _RefVenue.Contract.TotalSupply(&_RefVenue.CallOpts)
}

// Borrow is a paid mutator transaction binding the contract method 0x4b3fd148.
//
// Solidity: function borrow(uint256 assets, address receiver) returns(uint256 shares)
func (_RefVenue *RefVenueTransactor) Borrow(opts *bind.TransactOpts, assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "borrow", assets, receiver)
}

// Borrow is a paid mutator transaction binding the contract method 0x4b3fd148.
//
// Solidity: function borrow(uint256 assets, address receiver) returns(uint256 shares)
func (_RefVenue *RefVenueSession) Borrow(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Borrow(&_RefVenue.TransactOpts, assets, receiver)
}

// Borrow is a paid mutator transaction binding the contract method 0x4b3fd148.
//
// Solidity: function borrow(uint256 assets, address receiver) returns(uint256 shares)
func (_RefVenue *RefVenueTransactorSession) Borrow(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Borrow(&_RefVenue.TransactOpts, assets, receiver)
}

// ClearQueued is a paid mutator transaction binding the contract method 0x066e1ca0.
//
// Solidity: function clearQueued(bytes32 positionId) returns()
func (_RefVenue *RefVenueTransactor) ClearQueued(opts *bind.TransactOpts, positionId [32]byte) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "clearQueued", positionId)
}

// ClearQueued is a paid mutator transaction binding the contract method 0x066e1ca0.
//
// Solidity: function clearQueued(bytes32 positionId) returns()
func (_RefVenue *RefVenueSession) ClearQueued(positionId [32]byte) (*types.Transaction, error) {
	return _RefVenue.Contract.ClearQueued(&_RefVenue.TransactOpts, positionId)
}

// ClearQueued is a paid mutator transaction binding the contract method 0x066e1ca0.
//
// Solidity: function clearQueued(bytes32 positionId) returns()
func (_RefVenue *RefVenueTransactorSession) ClearQueued(positionId [32]byte) (*types.Transaction, error) {
	return _RefVenue.Contract.ClearQueued(&_RefVenue.TransactOpts, positionId)
}

// Liquidate is a paid mutator transaction binding the contract method 0x4914c008.
//
// Solidity: function liquidate(address borrower, uint256 seizedCollateral, address receiver) returns(uint256 repaidAssets)
func (_RefVenue *RefVenueTransactor) Liquidate(opts *bind.TransactOpts, borrower common.Address, seizedCollateral *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "liquidate", borrower, seizedCollateral, receiver)
}

// Liquidate is a paid mutator transaction binding the contract method 0x4914c008.
//
// Solidity: function liquidate(address borrower, uint256 seizedCollateral, address receiver) returns(uint256 repaidAssets)
func (_RefVenue *RefVenueSession) Liquidate(borrower common.Address, seizedCollateral *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Liquidate(&_RefVenue.TransactOpts, borrower, seizedCollateral, receiver)
}

// Liquidate is a paid mutator transaction binding the contract method 0x4914c008.
//
// Solidity: function liquidate(address borrower, uint256 seizedCollateral, address receiver) returns(uint256 repaidAssets)
func (_RefVenue *RefVenueTransactorSession) Liquidate(borrower common.Address, seizedCollateral *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Liquidate(&_RefVenue.TransactOpts, borrower, seizedCollateral, receiver)
}

// MarkQueued is a paid mutator transaction binding the contract method 0x6fd9ffc8.
//
// Solidity: function markQueued(bytes32 positionId, uint64 validUntil) returns()
func (_RefVenue *RefVenueTransactor) MarkQueued(opts *bind.TransactOpts, positionId [32]byte, validUntil uint64) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "markQueued", positionId, validUntil)
}

// MarkQueued is a paid mutator transaction binding the contract method 0x6fd9ffc8.
//
// Solidity: function markQueued(bytes32 positionId, uint64 validUntil) returns()
func (_RefVenue *RefVenueSession) MarkQueued(positionId [32]byte, validUntil uint64) (*types.Transaction, error) {
	return _RefVenue.Contract.MarkQueued(&_RefVenue.TransactOpts, positionId, validUntil)
}

// MarkQueued is a paid mutator transaction binding the contract method 0x6fd9ffc8.
//
// Solidity: function markQueued(bytes32 positionId, uint64 validUntil) returns()
func (_RefVenue *RefVenueTransactorSession) MarkQueued(positionId [32]byte, validUntil uint64) (*types.Transaction, error) {
	return _RefVenue.Contract.MarkQueued(&_RefVenue.TransactOpts, positionId, validUntil)
}

// Repay is a paid mutator transaction binding the contract method 0xb1e8f8ef.
//
// Solidity: function repay(uint256 assets, uint256 shares, address onBehalf) returns(uint256 assetsRepaid, uint256 sharesRepaid)
func (_RefVenue *RefVenueTransactor) Repay(opts *bind.TransactOpts, assets *big.Int, shares *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "repay", assets, shares, onBehalf)
}

// Repay is a paid mutator transaction binding the contract method 0xb1e8f8ef.
//
// Solidity: function repay(uint256 assets, uint256 shares, address onBehalf) returns(uint256 assetsRepaid, uint256 sharesRepaid)
func (_RefVenue *RefVenueSession) Repay(assets *big.Int, shares *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Repay(&_RefVenue.TransactOpts, assets, shares, onBehalf)
}

// Repay is a paid mutator transaction binding the contract method 0xb1e8f8ef.
//
// Solidity: function repay(uint256 assets, uint256 shares, address onBehalf) returns(uint256 assetsRepaid, uint256 sharesRepaid)
func (_RefVenue *RefVenueTransactorSession) Repay(assets *big.Int, shares *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Repay(&_RefVenue.TransactOpts, assets, shares, onBehalf)
}

// SettleFill is a paid mutator transaction binding the contract method 0x18d74517.
//
// Solidity: function settleFill(bytes32 positionId, uint256 collateralQty, uint256 usdcPaid, address collateralReceiver) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_RefVenue *RefVenueTransactor) SettleFill(opts *bind.TransactOpts, positionId [32]byte, collateralQty *big.Int, usdcPaid *big.Int, collateralReceiver common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "settleFill", positionId, collateralQty, usdcPaid, collateralReceiver)
}

// SettleFill is a paid mutator transaction binding the contract method 0x18d74517.
//
// Solidity: function settleFill(bytes32 positionId, uint256 collateralQty, uint256 usdcPaid, address collateralReceiver) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_RefVenue *RefVenueSession) SettleFill(positionId [32]byte, collateralQty *big.Int, usdcPaid *big.Int, collateralReceiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.SettleFill(&_RefVenue.TransactOpts, positionId, collateralQty, usdcPaid, collateralReceiver)
}

// SettleFill is a paid mutator transaction binding the contract method 0x18d74517.
//
// Solidity: function settleFill(bytes32 positionId, uint256 collateralQty, uint256 usdcPaid, address collateralReceiver) returns(uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_RefVenue *RefVenueTransactorSession) SettleFill(positionId [32]byte, collateralQty *big.Int, usdcPaid *big.Int, collateralReceiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.SettleFill(&_RefVenue.TransactOpts, positionId, collateralQty, usdcPaid, collateralReceiver)
}

// Supply is a paid mutator transaction binding the contract method 0x674032b8.
//
// Solidity: function supply(uint256 assets, address onBehalf) returns(uint256 shares)
func (_RefVenue *RefVenueTransactor) Supply(opts *bind.TransactOpts, assets *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "supply", assets, onBehalf)
}

// Supply is a paid mutator transaction binding the contract method 0x674032b8.
//
// Solidity: function supply(uint256 assets, address onBehalf) returns(uint256 shares)
func (_RefVenue *RefVenueSession) Supply(assets *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Supply(&_RefVenue.TransactOpts, assets, onBehalf)
}

// Supply is a paid mutator transaction binding the contract method 0x674032b8.
//
// Solidity: function supply(uint256 assets, address onBehalf) returns(uint256 shares)
func (_RefVenue *RefVenueTransactorSession) Supply(assets *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Supply(&_RefVenue.TransactOpts, assets, onBehalf)
}

// SupplyCollateral is a paid mutator transaction binding the contract method 0x62c5f6c7.
//
// Solidity: function supplyCollateral(uint256 assets, address onBehalf) returns()
func (_RefVenue *RefVenueTransactor) SupplyCollateral(opts *bind.TransactOpts, assets *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "supplyCollateral", assets, onBehalf)
}

// SupplyCollateral is a paid mutator transaction binding the contract method 0x62c5f6c7.
//
// Solidity: function supplyCollateral(uint256 assets, address onBehalf) returns()
func (_RefVenue *RefVenueSession) SupplyCollateral(assets *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.SupplyCollateral(&_RefVenue.TransactOpts, assets, onBehalf)
}

// SupplyCollateral is a paid mutator transaction binding the contract method 0x62c5f6c7.
//
// Solidity: function supplyCollateral(uint256 assets, address onBehalf) returns()
func (_RefVenue *RefVenueTransactorSession) SupplyCollateral(assets *big.Int, onBehalf common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.SupplyCollateral(&_RefVenue.TransactOpts, assets, onBehalf)
}

// Withdraw is a paid mutator transaction binding the contract method 0x00f714ce.
//
// Solidity: function withdraw(uint256 assets, address receiver) returns(uint256 shares)
func (_RefVenue *RefVenueTransactor) Withdraw(opts *bind.TransactOpts, assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "withdraw", assets, receiver)
}

// Withdraw is a paid mutator transaction binding the contract method 0x00f714ce.
//
// Solidity: function withdraw(uint256 assets, address receiver) returns(uint256 shares)
func (_RefVenue *RefVenueSession) Withdraw(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Withdraw(&_RefVenue.TransactOpts, assets, receiver)
}

// Withdraw is a paid mutator transaction binding the contract method 0x00f714ce.
//
// Solidity: function withdraw(uint256 assets, address receiver) returns(uint256 shares)
func (_RefVenue *RefVenueTransactorSession) Withdraw(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.Withdraw(&_RefVenue.TransactOpts, assets, receiver)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x0af504cc.
//
// Solidity: function withdrawCollateral(uint256 assets, address receiver) returns()
func (_RefVenue *RefVenueTransactor) WithdrawCollateral(opts *bind.TransactOpts, assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.contract.Transact(opts, "withdrawCollateral", assets, receiver)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x0af504cc.
//
// Solidity: function withdrawCollateral(uint256 assets, address receiver) returns()
func (_RefVenue *RefVenueSession) WithdrawCollateral(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.WithdrawCollateral(&_RefVenue.TransactOpts, assets, receiver)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x0af504cc.
//
// Solidity: function withdrawCollateral(uint256 assets, address receiver) returns()
func (_RefVenue *RefVenueTransactorSession) WithdrawCollateral(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _RefVenue.Contract.WithdrawCollateral(&_RefVenue.TransactOpts, assets, receiver)
}

// RefVenueBadDebtRecognizedIterator is returned from FilterBadDebtRecognized and is used to iterate over the raw logs and unpacked data for BadDebtRecognized events raised by the RefVenue contract.
type RefVenueBadDebtRecognizedIterator struct {
	Event *RefVenueBadDebtRecognized // Event containing the contract specifics and raw log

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
func (it *RefVenueBadDebtRecognizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueBadDebtRecognized)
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
		it.Event = new(RefVenueBadDebtRecognized)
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
func (it *RefVenueBadDebtRecognizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueBadDebtRecognizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueBadDebtRecognized represents a BadDebtRecognized event raised by the RefVenue contract.
type RefVenueBadDebtRecognized struct {
	PositionId [32]byte
	BadDebt    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBadDebtRecognized is a free log retrieval operation binding the contract event 0x94b9dbda89c2d971423fd7b7947436e4ea0bbebd3f1d216f5faa2b7449cf253a.
//
// Solidity: event BadDebtRecognized(bytes32 indexed positionId, uint256 badDebt)
func (_RefVenue *RefVenueFilterer) FilterBadDebtRecognized(opts *bind.FilterOpts, positionId [][32]byte) (*RefVenueBadDebtRecognizedIterator, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "BadDebtRecognized", positionIdRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueBadDebtRecognizedIterator{contract: _RefVenue.contract, event: "BadDebtRecognized", logs: logs, sub: sub}, nil
}

// WatchBadDebtRecognized is a free log subscription operation binding the contract event 0x94b9dbda89c2d971423fd7b7947436e4ea0bbebd3f1d216f5faa2b7449cf253a.
//
// Solidity: event BadDebtRecognized(bytes32 indexed positionId, uint256 badDebt)
func (_RefVenue *RefVenueFilterer) WatchBadDebtRecognized(opts *bind.WatchOpts, sink chan<- *RefVenueBadDebtRecognized, positionId [][32]byte) (event.Subscription, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "BadDebtRecognized", positionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueBadDebtRecognized)
				if err := _RefVenue.contract.UnpackLog(event, "BadDebtRecognized", log); err != nil {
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

// ParseBadDebtRecognized is a log parse operation binding the contract event 0x94b9dbda89c2d971423fd7b7947436e4ea0bbebd3f1d216f5faa2b7449cf253a.
//
// Solidity: event BadDebtRecognized(bytes32 indexed positionId, uint256 badDebt)
func (_RefVenue *RefVenueFilterer) ParseBadDebtRecognized(log types.Log) (*RefVenueBadDebtRecognized, error) {
	event := new(RefVenueBadDebtRecognized)
	if err := _RefVenue.contract.UnpackLog(event, "BadDebtRecognized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueBorrowedIterator is returned from FilterBorrowed and is used to iterate over the raw logs and unpacked data for Borrowed events raised by the RefVenue contract.
type RefVenueBorrowedIterator struct {
	Event *RefVenueBorrowed // Event containing the contract specifics and raw log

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
func (it *RefVenueBorrowedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueBorrowed)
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
		it.Event = new(RefVenueBorrowed)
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
func (it *RefVenueBorrowedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueBorrowedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueBorrowed represents a Borrowed event raised by the RefVenue contract.
type RefVenueBorrowed struct {
	Account  common.Address
	Receiver common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterBorrowed is a free log retrieval operation binding the contract event 0xc14e9e6b4d98a542b05a0f6b64acd5f4cbdb914be88432d87486b664e97071a7.
//
// Solidity: event Borrowed(address indexed account, address indexed receiver, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) FilterBorrowed(opts *bind.FilterOpts, account []common.Address, receiver []common.Address) (*RefVenueBorrowedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "Borrowed", accountRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueBorrowedIterator{contract: _RefVenue.contract, event: "Borrowed", logs: logs, sub: sub}, nil
}

// WatchBorrowed is a free log subscription operation binding the contract event 0xc14e9e6b4d98a542b05a0f6b64acd5f4cbdb914be88432d87486b664e97071a7.
//
// Solidity: event Borrowed(address indexed account, address indexed receiver, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) WatchBorrowed(opts *bind.WatchOpts, sink chan<- *RefVenueBorrowed, account []common.Address, receiver []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "Borrowed", accountRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueBorrowed)
				if err := _RefVenue.contract.UnpackLog(event, "Borrowed", log); err != nil {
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

// ParseBorrowed is a log parse operation binding the contract event 0xc14e9e6b4d98a542b05a0f6b64acd5f4cbdb914be88432d87486b664e97071a7.
//
// Solidity: event Borrowed(address indexed account, address indexed receiver, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) ParseBorrowed(log types.Log) (*RefVenueBorrowed, error) {
	event := new(RefVenueBorrowed)
	if err := _RefVenue.contract.UnpackLog(event, "Borrowed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueCollateralSuppliedIterator is returned from FilterCollateralSupplied and is used to iterate over the raw logs and unpacked data for CollateralSupplied events raised by the RefVenue contract.
type RefVenueCollateralSuppliedIterator struct {
	Event *RefVenueCollateralSupplied // Event containing the contract specifics and raw log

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
func (it *RefVenueCollateralSuppliedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueCollateralSupplied)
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
		it.Event = new(RefVenueCollateralSupplied)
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
func (it *RefVenueCollateralSuppliedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueCollateralSuppliedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueCollateralSupplied represents a CollateralSupplied event raised by the RefVenue contract.
type RefVenueCollateralSupplied struct {
	OnBehalf common.Address
	Assets   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCollateralSupplied is a free log retrieval operation binding the contract event 0xb0c1a992a318d3f9e5ee4ef9bce6d9310f55f81d40dd18429c1b4ad5aca3d0d1.
//
// Solidity: event CollateralSupplied(address indexed onBehalf, uint256 assets)
func (_RefVenue *RefVenueFilterer) FilterCollateralSupplied(opts *bind.FilterOpts, onBehalf []common.Address) (*RefVenueCollateralSuppliedIterator, error) {

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "CollateralSupplied", onBehalfRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueCollateralSuppliedIterator{contract: _RefVenue.contract, event: "CollateralSupplied", logs: logs, sub: sub}, nil
}

// WatchCollateralSupplied is a free log subscription operation binding the contract event 0xb0c1a992a318d3f9e5ee4ef9bce6d9310f55f81d40dd18429c1b4ad5aca3d0d1.
//
// Solidity: event CollateralSupplied(address indexed onBehalf, uint256 assets)
func (_RefVenue *RefVenueFilterer) WatchCollateralSupplied(opts *bind.WatchOpts, sink chan<- *RefVenueCollateralSupplied, onBehalf []common.Address) (event.Subscription, error) {

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "CollateralSupplied", onBehalfRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueCollateralSupplied)
				if err := _RefVenue.contract.UnpackLog(event, "CollateralSupplied", log); err != nil {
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

// ParseCollateralSupplied is a log parse operation binding the contract event 0xb0c1a992a318d3f9e5ee4ef9bce6d9310f55f81d40dd18429c1b4ad5aca3d0d1.
//
// Solidity: event CollateralSupplied(address indexed onBehalf, uint256 assets)
func (_RefVenue *RefVenueFilterer) ParseCollateralSupplied(log types.Log) (*RefVenueCollateralSupplied, error) {
	event := new(RefVenueCollateralSupplied)
	if err := _RefVenue.contract.UnpackLog(event, "CollateralSupplied", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueCollateralWithdrawnIterator is returned from FilterCollateralWithdrawn and is used to iterate over the raw logs and unpacked data for CollateralWithdrawn events raised by the RefVenue contract.
type RefVenueCollateralWithdrawnIterator struct {
	Event *RefVenueCollateralWithdrawn // Event containing the contract specifics and raw log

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
func (it *RefVenueCollateralWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueCollateralWithdrawn)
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
		it.Event = new(RefVenueCollateralWithdrawn)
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
func (it *RefVenueCollateralWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueCollateralWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueCollateralWithdrawn represents a CollateralWithdrawn event raised by the RefVenue contract.
type RefVenueCollateralWithdrawn struct {
	Account  common.Address
	Receiver common.Address
	Assets   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCollateralWithdrawn is a free log retrieval operation binding the contract event 0x45892a46e6cef329bb642da6d69846d324db43d19008edc141ed82382eda1bee.
//
// Solidity: event CollateralWithdrawn(address indexed account, address indexed receiver, uint256 assets)
func (_RefVenue *RefVenueFilterer) FilterCollateralWithdrawn(opts *bind.FilterOpts, account []common.Address, receiver []common.Address) (*RefVenueCollateralWithdrawnIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "CollateralWithdrawn", accountRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueCollateralWithdrawnIterator{contract: _RefVenue.contract, event: "CollateralWithdrawn", logs: logs, sub: sub}, nil
}

// WatchCollateralWithdrawn is a free log subscription operation binding the contract event 0x45892a46e6cef329bb642da6d69846d324db43d19008edc141ed82382eda1bee.
//
// Solidity: event CollateralWithdrawn(address indexed account, address indexed receiver, uint256 assets)
func (_RefVenue *RefVenueFilterer) WatchCollateralWithdrawn(opts *bind.WatchOpts, sink chan<- *RefVenueCollateralWithdrawn, account []common.Address, receiver []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "CollateralWithdrawn", accountRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueCollateralWithdrawn)
				if err := _RefVenue.contract.UnpackLog(event, "CollateralWithdrawn", log); err != nil {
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

// ParseCollateralWithdrawn is a log parse operation binding the contract event 0x45892a46e6cef329bb642da6d69846d324db43d19008edc141ed82382eda1bee.
//
// Solidity: event CollateralWithdrawn(address indexed account, address indexed receiver, uint256 assets)
func (_RefVenue *RefVenueFilterer) ParseCollateralWithdrawn(log types.Log) (*RefVenueCollateralWithdrawn, error) {
	event := new(RefVenueCollateralWithdrawn)
	if err := _RefVenue.contract.UnpackLog(event, "CollateralWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueCuredIterator is returned from FilterCured and is used to iterate over the raw logs and unpacked data for Cured events raised by the RefVenue contract.
type RefVenueCuredIterator struct {
	Event *RefVenueCured // Event containing the contract specifics and raw log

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
func (it *RefVenueCuredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueCured)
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
		it.Event = new(RefVenueCured)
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
func (it *RefVenueCuredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueCuredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueCured represents a Cured event raised by the RefVenue contract.
type RefVenueCured struct {
	PositionId [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCured is a free log retrieval operation binding the contract event 0x73517b05271852990e5d760920276ccf8a8580b78da5e28305e145d32b34649e.
//
// Solidity: event Cured(bytes32 indexed positionId)
func (_RefVenue *RefVenueFilterer) FilterCured(opts *bind.FilterOpts, positionId [][32]byte) (*RefVenueCuredIterator, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "Cured", positionIdRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueCuredIterator{contract: _RefVenue.contract, event: "Cured", logs: logs, sub: sub}, nil
}

// WatchCured is a free log subscription operation binding the contract event 0x73517b05271852990e5d760920276ccf8a8580b78da5e28305e145d32b34649e.
//
// Solidity: event Cured(bytes32 indexed positionId)
func (_RefVenue *RefVenueFilterer) WatchCured(opts *bind.WatchOpts, sink chan<- *RefVenueCured, positionId [][32]byte) (event.Subscription, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "Cured", positionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueCured)
				if err := _RefVenue.contract.UnpackLog(event, "Cured", log); err != nil {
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

// ParseCured is a log parse operation binding the contract event 0x73517b05271852990e5d760920276ccf8a8580b78da5e28305e145d32b34649e.
//
// Solidity: event Cured(bytes32 indexed positionId)
func (_RefVenue *RefVenueFilterer) ParseCured(log types.Log) (*RefVenueCured, error) {
	event := new(RefVenueCured)
	if err := _RefVenue.contract.UnpackLog(event, "Cured", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueFillSettledIterator is returned from FilterFillSettled and is used to iterate over the raw logs and unpacked data for FillSettled events raised by the RefVenue contract.
type RefVenueFillSettledIterator struct {
	Event *RefVenueFillSettled // Event containing the contract specifics and raw log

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
func (it *RefVenueFillSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueFillSettled)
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
		it.Event = new(RefVenueFillSettled)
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
func (it *RefVenueFillSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueFillSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueFillSettled represents a FillSettled event raised by the RefVenue contract.
type RefVenueFillSettled struct {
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
func (_RefVenue *RefVenueFilterer) FilterFillSettled(opts *bind.FilterOpts, positionId [][32]byte, receiver []common.Address) (*RefVenueFillSettledIterator, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "FillSettled", positionIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueFillSettledIterator{contract: _RefVenue.contract, event: "FillSettled", logs: logs, sub: sub}, nil
}

// WatchFillSettled is a free log subscription operation binding the contract event 0xa976f36485a90b58bcbc438931ac54ad8f8d58a5e3b34cd4606361e2c58ff047.
//
// Solidity: event FillSettled(bytes32 indexed positionId, address indexed receiver, uint256 collateralQty, uint256 usdcPaid, uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt)
func (_RefVenue *RefVenueFilterer) WatchFillSettled(opts *bind.WatchOpts, sink chan<- *RefVenueFillSettled, positionId [][32]byte, receiver []common.Address) (event.Subscription, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "FillSettled", positionIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueFillSettled)
				if err := _RefVenue.contract.UnpackLog(event, "FillSettled", log); err != nil {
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
func (_RefVenue *RefVenueFilterer) ParseFillSettled(log types.Log) (*RefVenueFillSettled, error) {
	event := new(RefVenueFillSettled)
	if err := _RefVenue.contract.UnpackLog(event, "FillSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueLiquidatedIterator is returned from FilterLiquidated and is used to iterate over the raw logs and unpacked data for Liquidated events raised by the RefVenue contract.
type RefVenueLiquidatedIterator struct {
	Event *RefVenueLiquidated // Event containing the contract specifics and raw log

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
func (it *RefVenueLiquidatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueLiquidated)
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
		it.Event = new(RefVenueLiquidated)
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
func (it *RefVenueLiquidatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueLiquidatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueLiquidated represents a Liquidated event raised by the RefVenue contract.
type RefVenueLiquidated struct {
	Borrower         common.Address
	Liquidator       common.Address
	SeizedCollateral *big.Int
	RepaidAssets     *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterLiquidated is a free log retrieval operation binding the contract event 0x1f0c6615429d1cdae0dfa233abf91d3b31cdbdd82c8081389832a61e1072f1ea.
//
// Solidity: event Liquidated(address indexed borrower, address indexed liquidator, uint256 seizedCollateral, uint256 repaidAssets)
func (_RefVenue *RefVenueFilterer) FilterLiquidated(opts *bind.FilterOpts, borrower []common.Address, liquidator []common.Address) (*RefVenueLiquidatedIterator, error) {

	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}
	var liquidatorRule []interface{}
	for _, liquidatorItem := range liquidator {
		liquidatorRule = append(liquidatorRule, liquidatorItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "Liquidated", borrowerRule, liquidatorRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueLiquidatedIterator{contract: _RefVenue.contract, event: "Liquidated", logs: logs, sub: sub}, nil
}

// WatchLiquidated is a free log subscription operation binding the contract event 0x1f0c6615429d1cdae0dfa233abf91d3b31cdbdd82c8081389832a61e1072f1ea.
//
// Solidity: event Liquidated(address indexed borrower, address indexed liquidator, uint256 seizedCollateral, uint256 repaidAssets)
func (_RefVenue *RefVenueFilterer) WatchLiquidated(opts *bind.WatchOpts, sink chan<- *RefVenueLiquidated, borrower []common.Address, liquidator []common.Address) (event.Subscription, error) {

	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}
	var liquidatorRule []interface{}
	for _, liquidatorItem := range liquidator {
		liquidatorRule = append(liquidatorRule, liquidatorItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "Liquidated", borrowerRule, liquidatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueLiquidated)
				if err := _RefVenue.contract.UnpackLog(event, "Liquidated", log); err != nil {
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

// ParseLiquidated is a log parse operation binding the contract event 0x1f0c6615429d1cdae0dfa233abf91d3b31cdbdd82c8081389832a61e1072f1ea.
//
// Solidity: event Liquidated(address indexed borrower, address indexed liquidator, uint256 seizedCollateral, uint256 repaidAssets)
func (_RefVenue *RefVenueFilterer) ParseLiquidated(log types.Log) (*RefVenueLiquidated, error) {
	event := new(RefVenueLiquidated)
	if err := _RefVenue.contract.UnpackLog(event, "Liquidated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueQueueClearedIterator is returned from FilterQueueCleared and is used to iterate over the raw logs and unpacked data for QueueCleared events raised by the RefVenue contract.
type RefVenueQueueClearedIterator struct {
	Event *RefVenueQueueCleared // Event containing the contract specifics and raw log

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
func (it *RefVenueQueueClearedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueQueueCleared)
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
		it.Event = new(RefVenueQueueCleared)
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
func (it *RefVenueQueueClearedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueQueueClearedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueQueueCleared represents a QueueCleared event raised by the RefVenue contract.
type RefVenueQueueCleared struct {
	PositionId [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQueueCleared is a free log retrieval operation binding the contract event 0xdc118e228f3ed103502b0871a6929e589bf2532d11498853ded2661670cc5cb2.
//
// Solidity: event QueueCleared(bytes32 indexed positionId)
func (_RefVenue *RefVenueFilterer) FilterQueueCleared(opts *bind.FilterOpts, positionId [][32]byte) (*RefVenueQueueClearedIterator, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "QueueCleared", positionIdRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueQueueClearedIterator{contract: _RefVenue.contract, event: "QueueCleared", logs: logs, sub: sub}, nil
}

// WatchQueueCleared is a free log subscription operation binding the contract event 0xdc118e228f3ed103502b0871a6929e589bf2532d11498853ded2661670cc5cb2.
//
// Solidity: event QueueCleared(bytes32 indexed positionId)
func (_RefVenue *RefVenueFilterer) WatchQueueCleared(opts *bind.WatchOpts, sink chan<- *RefVenueQueueCleared, positionId [][32]byte) (event.Subscription, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "QueueCleared", positionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueQueueCleared)
				if err := _RefVenue.contract.UnpackLog(event, "QueueCleared", log); err != nil {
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

// ParseQueueCleared is a log parse operation binding the contract event 0xdc118e228f3ed103502b0871a6929e589bf2532d11498853ded2661670cc5cb2.
//
// Solidity: event QueueCleared(bytes32 indexed positionId)
func (_RefVenue *RefVenueFilterer) ParseQueueCleared(log types.Log) (*RefVenueQueueCleared, error) {
	event := new(RefVenueQueueCleared)
	if err := _RefVenue.contract.UnpackLog(event, "QueueCleared", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueQueuedMarkedIterator is returned from FilterQueuedMarked and is used to iterate over the raw logs and unpacked data for QueuedMarked events raised by the RefVenue contract.
type RefVenueQueuedMarkedIterator struct {
	Event *RefVenueQueuedMarked // Event containing the contract specifics and raw log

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
func (it *RefVenueQueuedMarkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueQueuedMarked)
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
		it.Event = new(RefVenueQueuedMarked)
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
func (it *RefVenueQueuedMarkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueQueuedMarkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueQueuedMarked represents a QueuedMarked event raised by the RefVenue contract.
type RefVenueQueuedMarked struct {
	PositionId [32]byte
	ValidUntil uint64
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQueuedMarked is a free log retrieval operation binding the contract event 0x00dd2fabff8a4827d45a00329ea40e9f3bbbb5d00e8eb3d0e311204e0305750a.
//
// Solidity: event QueuedMarked(bytes32 indexed positionId, uint64 validUntil)
func (_RefVenue *RefVenueFilterer) FilterQueuedMarked(opts *bind.FilterOpts, positionId [][32]byte) (*RefVenueQueuedMarkedIterator, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "QueuedMarked", positionIdRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueQueuedMarkedIterator{contract: _RefVenue.contract, event: "QueuedMarked", logs: logs, sub: sub}, nil
}

// WatchQueuedMarked is a free log subscription operation binding the contract event 0x00dd2fabff8a4827d45a00329ea40e9f3bbbb5d00e8eb3d0e311204e0305750a.
//
// Solidity: event QueuedMarked(bytes32 indexed positionId, uint64 validUntil)
func (_RefVenue *RefVenueFilterer) WatchQueuedMarked(opts *bind.WatchOpts, sink chan<- *RefVenueQueuedMarked, positionId [][32]byte) (event.Subscription, error) {

	var positionIdRule []interface{}
	for _, positionIdItem := range positionId {
		positionIdRule = append(positionIdRule, positionIdItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "QueuedMarked", positionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueQueuedMarked)
				if err := _RefVenue.contract.UnpackLog(event, "QueuedMarked", log); err != nil {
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

// ParseQueuedMarked is a log parse operation binding the contract event 0x00dd2fabff8a4827d45a00329ea40e9f3bbbb5d00e8eb3d0e311204e0305750a.
//
// Solidity: event QueuedMarked(bytes32 indexed positionId, uint64 validUntil)
func (_RefVenue *RefVenueFilterer) ParseQueuedMarked(log types.Log) (*RefVenueQueuedMarked, error) {
	event := new(RefVenueQueuedMarked)
	if err := _RefVenue.contract.UnpackLog(event, "QueuedMarked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueRepaidIterator is returned from FilterRepaid and is used to iterate over the raw logs and unpacked data for Repaid events raised by the RefVenue contract.
type RefVenueRepaidIterator struct {
	Event *RefVenueRepaid // Event containing the contract specifics and raw log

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
func (it *RefVenueRepaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueRepaid)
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
		it.Event = new(RefVenueRepaid)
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
func (it *RefVenueRepaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueRepaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueRepaid represents a Repaid event raised by the RefVenue contract.
type RefVenueRepaid struct {
	OnBehalf common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRepaid is a free log retrieval operation binding the contract event 0x1b8cd61ed43bec7c6bdad3a18ffee613f99c853d16c50678d248d879e1b43438.
//
// Solidity: event Repaid(address indexed onBehalf, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) FilterRepaid(opts *bind.FilterOpts, onBehalf []common.Address) (*RefVenueRepaidIterator, error) {

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "Repaid", onBehalfRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueRepaidIterator{contract: _RefVenue.contract, event: "Repaid", logs: logs, sub: sub}, nil
}

// WatchRepaid is a free log subscription operation binding the contract event 0x1b8cd61ed43bec7c6bdad3a18ffee613f99c853d16c50678d248d879e1b43438.
//
// Solidity: event Repaid(address indexed onBehalf, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) WatchRepaid(opts *bind.WatchOpts, sink chan<- *RefVenueRepaid, onBehalf []common.Address) (event.Subscription, error) {

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "Repaid", onBehalfRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueRepaid)
				if err := _RefVenue.contract.UnpackLog(event, "Repaid", log); err != nil {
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

// ParseRepaid is a log parse operation binding the contract event 0x1b8cd61ed43bec7c6bdad3a18ffee613f99c853d16c50678d248d879e1b43438.
//
// Solidity: event Repaid(address indexed onBehalf, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) ParseRepaid(log types.Log) (*RefVenueRepaid, error) {
	event := new(RefVenueRepaid)
	if err := _RefVenue.contract.UnpackLog(event, "Repaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueSuppliedIterator is returned from FilterSupplied and is used to iterate over the raw logs and unpacked data for Supplied events raised by the RefVenue contract.
type RefVenueSuppliedIterator struct {
	Event *RefVenueSupplied // Event containing the contract specifics and raw log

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
func (it *RefVenueSuppliedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueSupplied)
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
		it.Event = new(RefVenueSupplied)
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
func (it *RefVenueSuppliedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueSuppliedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueSupplied represents a Supplied event raised by the RefVenue contract.
type RefVenueSupplied struct {
	OnBehalf common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSupplied is a free log retrieval operation binding the contract event 0x5c2c0d2616a06b35bb159b4d7e227972b59bb33f8d5229ca0e5e438259bfd5d3.
//
// Solidity: event Supplied(address indexed onBehalf, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) FilterSupplied(opts *bind.FilterOpts, onBehalf []common.Address) (*RefVenueSuppliedIterator, error) {

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "Supplied", onBehalfRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueSuppliedIterator{contract: _RefVenue.contract, event: "Supplied", logs: logs, sub: sub}, nil
}

// WatchSupplied is a free log subscription operation binding the contract event 0x5c2c0d2616a06b35bb159b4d7e227972b59bb33f8d5229ca0e5e438259bfd5d3.
//
// Solidity: event Supplied(address indexed onBehalf, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) WatchSupplied(opts *bind.WatchOpts, sink chan<- *RefVenueSupplied, onBehalf []common.Address) (event.Subscription, error) {

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "Supplied", onBehalfRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueSupplied)
				if err := _RefVenue.contract.UnpackLog(event, "Supplied", log); err != nil {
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

// ParseSupplied is a log parse operation binding the contract event 0x5c2c0d2616a06b35bb159b4d7e227972b59bb33f8d5229ca0e5e438259bfd5d3.
//
// Solidity: event Supplied(address indexed onBehalf, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) ParseSupplied(log types.Log) (*RefVenueSupplied, error) {
	event := new(RefVenueSupplied)
	if err := _RefVenue.contract.UnpackLog(event, "Supplied", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RefVenueWithdrawnIterator is returned from FilterWithdrawn and is used to iterate over the raw logs and unpacked data for Withdrawn events raised by the RefVenue contract.
type RefVenueWithdrawnIterator struct {
	Event *RefVenueWithdrawn // Event containing the contract specifics and raw log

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
func (it *RefVenueWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RefVenueWithdrawn)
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
		it.Event = new(RefVenueWithdrawn)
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
func (it *RefVenueWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RefVenueWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RefVenueWithdrawn represents a Withdrawn event raised by the RefVenue contract.
type RefVenueWithdrawn struct {
	Account  common.Address
	Receiver common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdrawn is a free log retrieval operation binding the contract event 0x91fb9d98b786c57d74c099ccd2beca1739e9f6a81fb49001ca465c4b7591bbe2.
//
// Solidity: event Withdrawn(address indexed account, address indexed receiver, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) FilterWithdrawn(opts *bind.FilterOpts, account []common.Address, receiver []common.Address) (*RefVenueWithdrawnIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.FilterLogs(opts, "Withdrawn", accountRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &RefVenueWithdrawnIterator{contract: _RefVenue.contract, event: "Withdrawn", logs: logs, sub: sub}, nil
}

// WatchWithdrawn is a free log subscription operation binding the contract event 0x91fb9d98b786c57d74c099ccd2beca1739e9f6a81fb49001ca465c4b7591bbe2.
//
// Solidity: event Withdrawn(address indexed account, address indexed receiver, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) WatchWithdrawn(opts *bind.WatchOpts, sink chan<- *RefVenueWithdrawn, account []common.Address, receiver []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _RefVenue.contract.WatchLogs(opts, "Withdrawn", accountRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RefVenueWithdrawn)
				if err := _RefVenue.contract.UnpackLog(event, "Withdrawn", log); err != nil {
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

// ParseWithdrawn is a log parse operation binding the contract event 0x91fb9d98b786c57d74c099ccd2beca1739e9f6a81fb49001ca465c4b7591bbe2.
//
// Solidity: event Withdrawn(address indexed account, address indexed receiver, uint256 assets, uint256 shares)
func (_RefVenue *RefVenueFilterer) ParseWithdrawn(log types.Log) (*RefVenueWithdrawn, error) {
	event := new(RefVenueWithdrawn)
	if err := _RefVenue.contract.UnpackLog(event, "Withdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
