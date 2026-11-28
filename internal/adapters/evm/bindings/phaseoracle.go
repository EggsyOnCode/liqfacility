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

// IPhaseOraclePhaseRecord is an auto generated low-level Go binding around an user-defined struct.
type IPhaseOraclePhaseRecord struct {
	Phase       uint8
	ValidUntil  uint64
	PublishedAt uint64
}

// PhaseOracleMetaData contains all meta data concerning the PhaseOracle contract.
var PhaseOracleMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"operator_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"coverageOf\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"isOpenMarketLiquidationAllowed\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"operator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"phaseOf\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumIPhaseOracle.Phase\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"recordOf\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"record\",\"type\":\"tuple\",\"internalType\":\"structIPhaseOracle.PhaseRecord\",\"components\":[{\"name\":\"phase\",\"type\":\"uint8\",\"internalType\":\"enumIPhaseOracle.Phase\"},{\"name\":\"validUntil\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"publishedAt\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]},{\"name\":\"expired\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setCoverage\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setOperator\",\"inputs\":[{\"name\":\"newOperator\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setPhase\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"phase\",\"type\":\"uint8\",\"internalType\":\"enumIPhaseOracle.Phase\"},{\"name\":\"validUntil\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"CoverageSet\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"coverageBps\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"},{\"name\":\"validUntil\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"publishedAt\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorChanged\",\"inputs\":[{\"name\":\"previousOperator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOperator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PhasePublished\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"phase\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumIPhaseOracle.Phase\"},{\"name\":\"validUntil\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"publishedAt\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"NotOperator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unimplemented\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ValidUntilNotInFuture\",\"inputs\":[{\"name\":\"validUntil\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"nowTimestamp\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]}]",
}

// PhaseOracleABI is the input ABI used to generate the binding from.
// Deprecated: Use PhaseOracleMetaData.ABI instead.
var PhaseOracleABI = PhaseOracleMetaData.ABI

// PhaseOracle is an auto generated Go binding around an Ethereum contract.
type PhaseOracle struct {
	PhaseOracleCaller     // Read-only binding to the contract
	PhaseOracleTransactor // Write-only binding to the contract
	PhaseOracleFilterer   // Log filterer for contract events
}

// PhaseOracleCaller is an auto generated read-only Go binding around an Ethereum contract.
type PhaseOracleCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PhaseOracleTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PhaseOracleTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PhaseOracleFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PhaseOracleFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PhaseOracleSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PhaseOracleSession struct {
	Contract     *PhaseOracle      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PhaseOracleCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PhaseOracleCallerSession struct {
	Contract *PhaseOracleCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// PhaseOracleTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PhaseOracleTransactorSession struct {
	Contract     *PhaseOracleTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// PhaseOracleRaw is an auto generated low-level Go binding around an Ethereum contract.
type PhaseOracleRaw struct {
	Contract *PhaseOracle // Generic contract binding to access the raw methods on
}

// PhaseOracleCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PhaseOracleCallerRaw struct {
	Contract *PhaseOracleCaller // Generic read-only contract binding to access the raw methods on
}

// PhaseOracleTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PhaseOracleTransactorRaw struct {
	Contract *PhaseOracleTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPhaseOracle creates a new instance of PhaseOracle, bound to a specific deployed contract.
func NewPhaseOracle(address common.Address, backend bind.ContractBackend) (*PhaseOracle, error) {
	contract, err := bindPhaseOracle(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PhaseOracle{PhaseOracleCaller: PhaseOracleCaller{contract: contract}, PhaseOracleTransactor: PhaseOracleTransactor{contract: contract}, PhaseOracleFilterer: PhaseOracleFilterer{contract: contract}}, nil
}

// NewPhaseOracleCaller creates a new read-only instance of PhaseOracle, bound to a specific deployed contract.
func NewPhaseOracleCaller(address common.Address, caller bind.ContractCaller) (*PhaseOracleCaller, error) {
	contract, err := bindPhaseOracle(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PhaseOracleCaller{contract: contract}, nil
}

// NewPhaseOracleTransactor creates a new write-only instance of PhaseOracle, bound to a specific deployed contract.
func NewPhaseOracleTransactor(address common.Address, transactor bind.ContractTransactor) (*PhaseOracleTransactor, error) {
	contract, err := bindPhaseOracle(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PhaseOracleTransactor{contract: contract}, nil
}

// NewPhaseOracleFilterer creates a new log filterer instance of PhaseOracle, bound to a specific deployed contract.
func NewPhaseOracleFilterer(address common.Address, filterer bind.ContractFilterer) (*PhaseOracleFilterer, error) {
	contract, err := bindPhaseOracle(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PhaseOracleFilterer{contract: contract}, nil
}

// bindPhaseOracle binds a generic wrapper to an already deployed contract.
func bindPhaseOracle(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PhaseOracleMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PhaseOracle *PhaseOracleRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PhaseOracle.Contract.PhaseOracleCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PhaseOracle *PhaseOracleRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PhaseOracle.Contract.PhaseOracleTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PhaseOracle *PhaseOracleRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PhaseOracle.Contract.PhaseOracleTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PhaseOracle *PhaseOracleCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PhaseOracle.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PhaseOracle *PhaseOracleTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PhaseOracle.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PhaseOracle *PhaseOracleTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PhaseOracle.Contract.contract.Transact(opts, method, params...)
}

// CoverageOf is a free data retrieval call binding the contract method 0x12045987.
//
// Solidity: function coverageOf(address ) pure returns(uint32)
func (_PhaseOracle *PhaseOracleCaller) CoverageOf(opts *bind.CallOpts, arg0 common.Address) (uint32, error) {
	var out []interface{}
	err := _PhaseOracle.contract.Call(opts, &out, "coverageOf", arg0)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// CoverageOf is a free data retrieval call binding the contract method 0x12045987.
//
// Solidity: function coverageOf(address ) pure returns(uint32)
func (_PhaseOracle *PhaseOracleSession) CoverageOf(arg0 common.Address) (uint32, error) {
	return _PhaseOracle.Contract.CoverageOf(&_PhaseOracle.CallOpts, arg0)
}

// CoverageOf is a free data retrieval call binding the contract method 0x12045987.
//
// Solidity: function coverageOf(address ) pure returns(uint32)
func (_PhaseOracle *PhaseOracleCallerSession) CoverageOf(arg0 common.Address) (uint32, error) {
	return _PhaseOracle.Contract.CoverageOf(&_PhaseOracle.CallOpts, arg0)
}

// IsOpenMarketLiquidationAllowed is a free data retrieval call binding the contract method 0xcc9de252.
//
// Solidity: function isOpenMarketLiquidationAllowed(address asset) view returns(bool)
func (_PhaseOracle *PhaseOracleCaller) IsOpenMarketLiquidationAllowed(opts *bind.CallOpts, asset common.Address) (bool, error) {
	var out []interface{}
	err := _PhaseOracle.contract.Call(opts, &out, "isOpenMarketLiquidationAllowed", asset)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsOpenMarketLiquidationAllowed is a free data retrieval call binding the contract method 0xcc9de252.
//
// Solidity: function isOpenMarketLiquidationAllowed(address asset) view returns(bool)
func (_PhaseOracle *PhaseOracleSession) IsOpenMarketLiquidationAllowed(asset common.Address) (bool, error) {
	return _PhaseOracle.Contract.IsOpenMarketLiquidationAllowed(&_PhaseOracle.CallOpts, asset)
}

// IsOpenMarketLiquidationAllowed is a free data retrieval call binding the contract method 0xcc9de252.
//
// Solidity: function isOpenMarketLiquidationAllowed(address asset) view returns(bool)
func (_PhaseOracle *PhaseOracleCallerSession) IsOpenMarketLiquidationAllowed(asset common.Address) (bool, error) {
	return _PhaseOracle.Contract.IsOpenMarketLiquidationAllowed(&_PhaseOracle.CallOpts, asset)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_PhaseOracle *PhaseOracleCaller) Operator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PhaseOracle.contract.Call(opts, &out, "operator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_PhaseOracle *PhaseOracleSession) Operator() (common.Address, error) {
	return _PhaseOracle.Contract.Operator(&_PhaseOracle.CallOpts)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_PhaseOracle *PhaseOracleCallerSession) Operator() (common.Address, error) {
	return _PhaseOracle.Contract.Operator(&_PhaseOracle.CallOpts)
}

// PhaseOf is a free data retrieval call binding the contract method 0xaab94cef.
//
// Solidity: function phaseOf(address asset) view returns(uint8)
func (_PhaseOracle *PhaseOracleCaller) PhaseOf(opts *bind.CallOpts, asset common.Address) (uint8, error) {
	var out []interface{}
	err := _PhaseOracle.contract.Call(opts, &out, "phaseOf", asset)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// PhaseOf is a free data retrieval call binding the contract method 0xaab94cef.
//
// Solidity: function phaseOf(address asset) view returns(uint8)
func (_PhaseOracle *PhaseOracleSession) PhaseOf(asset common.Address) (uint8, error) {
	return _PhaseOracle.Contract.PhaseOf(&_PhaseOracle.CallOpts, asset)
}

// PhaseOf is a free data retrieval call binding the contract method 0xaab94cef.
//
// Solidity: function phaseOf(address asset) view returns(uint8)
func (_PhaseOracle *PhaseOracleCallerSession) PhaseOf(asset common.Address) (uint8, error) {
	return _PhaseOracle.Contract.PhaseOf(&_PhaseOracle.CallOpts, asset)
}

// RecordOf is a free data retrieval call binding the contract method 0xc06ac6a3.
//
// Solidity: function recordOf(address asset) view returns((uint8,uint64,uint64) record, bool expired)
func (_PhaseOracle *PhaseOracleCaller) RecordOf(opts *bind.CallOpts, asset common.Address) (struct {
	Record  IPhaseOraclePhaseRecord
	Expired bool
}, error) {
	var out []interface{}
	err := _PhaseOracle.contract.Call(opts, &out, "recordOf", asset)

	outstruct := new(struct {
		Record  IPhaseOraclePhaseRecord
		Expired bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Record = *abi.ConvertType(out[0], new(IPhaseOraclePhaseRecord)).(*IPhaseOraclePhaseRecord)
	outstruct.Expired = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// RecordOf is a free data retrieval call binding the contract method 0xc06ac6a3.
//
// Solidity: function recordOf(address asset) view returns((uint8,uint64,uint64) record, bool expired)
func (_PhaseOracle *PhaseOracleSession) RecordOf(asset common.Address) (struct {
	Record  IPhaseOraclePhaseRecord
	Expired bool
}, error) {
	return _PhaseOracle.Contract.RecordOf(&_PhaseOracle.CallOpts, asset)
}

// RecordOf is a free data retrieval call binding the contract method 0xc06ac6a3.
//
// Solidity: function recordOf(address asset) view returns((uint8,uint64,uint64) record, bool expired)
func (_PhaseOracle *PhaseOracleCallerSession) RecordOf(asset common.Address) (struct {
	Record  IPhaseOraclePhaseRecord
	Expired bool
}, error) {
	return _PhaseOracle.Contract.RecordOf(&_PhaseOracle.CallOpts, asset)
}

// SetCoverage is a free data retrieval call binding the contract method 0x5191e5d3.
//
// Solidity: function setCoverage(address , uint32 , uint64 ) view returns()
func (_PhaseOracle *PhaseOracleCaller) SetCoverage(opts *bind.CallOpts, arg0 common.Address, arg1 uint32, arg2 uint64) error {
	var out []interface{}
	err := _PhaseOracle.contract.Call(opts, &out, "setCoverage", arg0, arg1, arg2)

	if err != nil {
		return err
	}

	return err

}

// SetCoverage is a free data retrieval call binding the contract method 0x5191e5d3.
//
// Solidity: function setCoverage(address , uint32 , uint64 ) view returns()
func (_PhaseOracle *PhaseOracleSession) SetCoverage(arg0 common.Address, arg1 uint32, arg2 uint64) error {
	return _PhaseOracle.Contract.SetCoverage(&_PhaseOracle.CallOpts, arg0, arg1, arg2)
}

// SetCoverage is a free data retrieval call binding the contract method 0x5191e5d3.
//
// Solidity: function setCoverage(address , uint32 , uint64 ) view returns()
func (_PhaseOracle *PhaseOracleCallerSession) SetCoverage(arg0 common.Address, arg1 uint32, arg2 uint64) error {
	return _PhaseOracle.Contract.SetCoverage(&_PhaseOracle.CallOpts, arg0, arg1, arg2)
}

// SetOperator is a paid mutator transaction binding the contract method 0xb3ab15fb.
//
// Solidity: function setOperator(address newOperator) returns()
func (_PhaseOracle *PhaseOracleTransactor) SetOperator(opts *bind.TransactOpts, newOperator common.Address) (*types.Transaction, error) {
	return _PhaseOracle.contract.Transact(opts, "setOperator", newOperator)
}

// SetOperator is a paid mutator transaction binding the contract method 0xb3ab15fb.
//
// Solidity: function setOperator(address newOperator) returns()
func (_PhaseOracle *PhaseOracleSession) SetOperator(newOperator common.Address) (*types.Transaction, error) {
	return _PhaseOracle.Contract.SetOperator(&_PhaseOracle.TransactOpts, newOperator)
}

// SetOperator is a paid mutator transaction binding the contract method 0xb3ab15fb.
//
// Solidity: function setOperator(address newOperator) returns()
func (_PhaseOracle *PhaseOracleTransactorSession) SetOperator(newOperator common.Address) (*types.Transaction, error) {
	return _PhaseOracle.Contract.SetOperator(&_PhaseOracle.TransactOpts, newOperator)
}

// SetPhase is a paid mutator transaction binding the contract method 0x317e2e66.
//
// Solidity: function setPhase(address asset, uint8 phase, uint64 validUntil) returns()
func (_PhaseOracle *PhaseOracleTransactor) SetPhase(opts *bind.TransactOpts, asset common.Address, phase uint8, validUntil uint64) (*types.Transaction, error) {
	return _PhaseOracle.contract.Transact(opts, "setPhase", asset, phase, validUntil)
}

// SetPhase is a paid mutator transaction binding the contract method 0x317e2e66.
//
// Solidity: function setPhase(address asset, uint8 phase, uint64 validUntil) returns()
func (_PhaseOracle *PhaseOracleSession) SetPhase(asset common.Address, phase uint8, validUntil uint64) (*types.Transaction, error) {
	return _PhaseOracle.Contract.SetPhase(&_PhaseOracle.TransactOpts, asset, phase, validUntil)
}

// SetPhase is a paid mutator transaction binding the contract method 0x317e2e66.
//
// Solidity: function setPhase(address asset, uint8 phase, uint64 validUntil) returns()
func (_PhaseOracle *PhaseOracleTransactorSession) SetPhase(asset common.Address, phase uint8, validUntil uint64) (*types.Transaction, error) {
	return _PhaseOracle.Contract.SetPhase(&_PhaseOracle.TransactOpts, asset, phase, validUntil)
}

// PhaseOracleCoverageSetIterator is returned from FilterCoverageSet and is used to iterate over the raw logs and unpacked data for CoverageSet events raised by the PhaseOracle contract.
type PhaseOracleCoverageSetIterator struct {
	Event *PhaseOracleCoverageSet // Event containing the contract specifics and raw log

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
func (it *PhaseOracleCoverageSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PhaseOracleCoverageSet)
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
		it.Event = new(PhaseOracleCoverageSet)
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
func (it *PhaseOracleCoverageSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PhaseOracleCoverageSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PhaseOracleCoverageSet represents a CoverageSet event raised by the PhaseOracle contract.
type PhaseOracleCoverageSet struct {
	Token       common.Address
	CoverageBps uint32
	ValidUntil  uint64
	PublishedAt uint64
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterCoverageSet is a free log retrieval operation binding the contract event 0x702b16a6bda8d92b1aaf5d14e3d85a0db68b16efa307f001d1c66304e14472d4.
//
// Solidity: event CoverageSet(address indexed token, uint32 coverageBps, uint64 validUntil, uint64 publishedAt)
func (_PhaseOracle *PhaseOracleFilterer) FilterCoverageSet(opts *bind.FilterOpts, token []common.Address) (*PhaseOracleCoverageSetIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _PhaseOracle.contract.FilterLogs(opts, "CoverageSet", tokenRule)
	if err != nil {
		return nil, err
	}
	return &PhaseOracleCoverageSetIterator{contract: _PhaseOracle.contract, event: "CoverageSet", logs: logs, sub: sub}, nil
}

// WatchCoverageSet is a free log subscription operation binding the contract event 0x702b16a6bda8d92b1aaf5d14e3d85a0db68b16efa307f001d1c66304e14472d4.
//
// Solidity: event CoverageSet(address indexed token, uint32 coverageBps, uint64 validUntil, uint64 publishedAt)
func (_PhaseOracle *PhaseOracleFilterer) WatchCoverageSet(opts *bind.WatchOpts, sink chan<- *PhaseOracleCoverageSet, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _PhaseOracle.contract.WatchLogs(opts, "CoverageSet", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PhaseOracleCoverageSet)
				if err := _PhaseOracle.contract.UnpackLog(event, "CoverageSet", log); err != nil {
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

// ParseCoverageSet is a log parse operation binding the contract event 0x702b16a6bda8d92b1aaf5d14e3d85a0db68b16efa307f001d1c66304e14472d4.
//
// Solidity: event CoverageSet(address indexed token, uint32 coverageBps, uint64 validUntil, uint64 publishedAt)
func (_PhaseOracle *PhaseOracleFilterer) ParseCoverageSet(log types.Log) (*PhaseOracleCoverageSet, error) {
	event := new(PhaseOracleCoverageSet)
	if err := _PhaseOracle.contract.UnpackLog(event, "CoverageSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PhaseOracleOperatorChangedIterator is returned from FilterOperatorChanged and is used to iterate over the raw logs and unpacked data for OperatorChanged events raised by the PhaseOracle contract.
type PhaseOracleOperatorChangedIterator struct {
	Event *PhaseOracleOperatorChanged // Event containing the contract specifics and raw log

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
func (it *PhaseOracleOperatorChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PhaseOracleOperatorChanged)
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
		it.Event = new(PhaseOracleOperatorChanged)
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
func (it *PhaseOracleOperatorChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PhaseOracleOperatorChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PhaseOracleOperatorChanged represents a OperatorChanged event raised by the PhaseOracle contract.
type PhaseOracleOperatorChanged struct {
	PreviousOperator common.Address
	NewOperator      common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterOperatorChanged is a free log retrieval operation binding the contract event 0xd58299b712891143e76310d5e664c4203c940a67db37cf856bdaa3c5c76a802c.
//
// Solidity: event OperatorChanged(address indexed previousOperator, address indexed newOperator)
func (_PhaseOracle *PhaseOracleFilterer) FilterOperatorChanged(opts *bind.FilterOpts, previousOperator []common.Address, newOperator []common.Address) (*PhaseOracleOperatorChangedIterator, error) {

	var previousOperatorRule []interface{}
	for _, previousOperatorItem := range previousOperator {
		previousOperatorRule = append(previousOperatorRule, previousOperatorItem)
	}
	var newOperatorRule []interface{}
	for _, newOperatorItem := range newOperator {
		newOperatorRule = append(newOperatorRule, newOperatorItem)
	}

	logs, sub, err := _PhaseOracle.contract.FilterLogs(opts, "OperatorChanged", previousOperatorRule, newOperatorRule)
	if err != nil {
		return nil, err
	}
	return &PhaseOracleOperatorChangedIterator{contract: _PhaseOracle.contract, event: "OperatorChanged", logs: logs, sub: sub}, nil
}

// WatchOperatorChanged is a free log subscription operation binding the contract event 0xd58299b712891143e76310d5e664c4203c940a67db37cf856bdaa3c5c76a802c.
//
// Solidity: event OperatorChanged(address indexed previousOperator, address indexed newOperator)
func (_PhaseOracle *PhaseOracleFilterer) WatchOperatorChanged(opts *bind.WatchOpts, sink chan<- *PhaseOracleOperatorChanged, previousOperator []common.Address, newOperator []common.Address) (event.Subscription, error) {

	var previousOperatorRule []interface{}
	for _, previousOperatorItem := range previousOperator {
		previousOperatorRule = append(previousOperatorRule, previousOperatorItem)
	}
	var newOperatorRule []interface{}
	for _, newOperatorItem := range newOperator {
		newOperatorRule = append(newOperatorRule, newOperatorItem)
	}

	logs, sub, err := _PhaseOracle.contract.WatchLogs(opts, "OperatorChanged", previousOperatorRule, newOperatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PhaseOracleOperatorChanged)
				if err := _PhaseOracle.contract.UnpackLog(event, "OperatorChanged", log); err != nil {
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
func (_PhaseOracle *PhaseOracleFilterer) ParseOperatorChanged(log types.Log) (*PhaseOracleOperatorChanged, error) {
	event := new(PhaseOracleOperatorChanged)
	if err := _PhaseOracle.contract.UnpackLog(event, "OperatorChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PhaseOraclePhasePublishedIterator is returned from FilterPhasePublished and is used to iterate over the raw logs and unpacked data for PhasePublished events raised by the PhaseOracle contract.
type PhaseOraclePhasePublishedIterator struct {
	Event *PhaseOraclePhasePublished // Event containing the contract specifics and raw log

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
func (it *PhaseOraclePhasePublishedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PhaseOraclePhasePublished)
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
		it.Event = new(PhaseOraclePhasePublished)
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
func (it *PhaseOraclePhasePublishedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PhaseOraclePhasePublishedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PhaseOraclePhasePublished represents a PhasePublished event raised by the PhaseOracle contract.
type PhaseOraclePhasePublished struct {
	Asset       common.Address
	Phase       uint8
	ValidUntil  uint64
	PublishedAt uint64
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPhasePublished is a free log retrieval operation binding the contract event 0x0ffb67df317ebfd71761db5ac30ec667ed079fc06cafda44d7b961f57ccbb780.
//
// Solidity: event PhasePublished(address indexed asset, uint8 phase, uint64 validUntil, uint64 publishedAt)
func (_PhaseOracle *PhaseOracleFilterer) FilterPhasePublished(opts *bind.FilterOpts, asset []common.Address) (*PhaseOraclePhasePublishedIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _PhaseOracle.contract.FilterLogs(opts, "PhasePublished", assetRule)
	if err != nil {
		return nil, err
	}
	return &PhaseOraclePhasePublishedIterator{contract: _PhaseOracle.contract, event: "PhasePublished", logs: logs, sub: sub}, nil
}

// WatchPhasePublished is a free log subscription operation binding the contract event 0x0ffb67df317ebfd71761db5ac30ec667ed079fc06cafda44d7b961f57ccbb780.
//
// Solidity: event PhasePublished(address indexed asset, uint8 phase, uint64 validUntil, uint64 publishedAt)
func (_PhaseOracle *PhaseOracleFilterer) WatchPhasePublished(opts *bind.WatchOpts, sink chan<- *PhaseOraclePhasePublished, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _PhaseOracle.contract.WatchLogs(opts, "PhasePublished", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PhaseOraclePhasePublished)
				if err := _PhaseOracle.contract.UnpackLog(event, "PhasePublished", log); err != nil {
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

// ParsePhasePublished is a log parse operation binding the contract event 0x0ffb67df317ebfd71761db5ac30ec667ed079fc06cafda44d7b961f57ccbb780.
//
// Solidity: event PhasePublished(address indexed asset, uint8 phase, uint64 validUntil, uint64 publishedAt)
func (_PhaseOracle *PhaseOracleFilterer) ParsePhasePublished(log types.Log) (*PhaseOraclePhasePublished, error) {
	event := new(PhaseOraclePhasePublished)
	if err := _PhaseOracle.contract.UnpackLog(event, "PhasePublished", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
