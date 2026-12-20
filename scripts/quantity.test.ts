import assert from 'node:assert/strict'
import test from 'node:test'
import {
  adjustQuantity,
  formatQuantity,
  isWeightedBarcode,
  lineAmount,
  parseQuantity,
} from '../src/utils/quantity.ts'

test('5-digit barcodes, including zero padding, are sold by weight', () => {
  assert.equal(isWeightedBarcode('00009'), true)
  assert.equal(isWeightedBarcode(' 66666 '), true)
  assert.equal(isWeightedBarcode('12345'), true)
  assert.equal(isWeightedBarcode('0009'), false)
  assert.equal(isWeightedBarcode('9614000819039'), false)
  assert.equal(isWeightedBarcode('5555'), false)
})

test('weighted quantities accept decimals, Arabic digits, and fractions', () => {
  assert.equal(parseQuantity('0.75', true), 0.75)
  assert.equal(parseQuantity('0,5', true), 0.5)
  assert.equal(parseQuantity('١٫٢٥', true), 1.25)
  assert.equal(parseQuantity('1/2', true), 0.5)
  assert.equal(parseQuantity('3/4', true), 0.75)
  assert.equal(parseQuantity('0', true), 0)
  assert.equal(parseQuantity('', true), null)
  assert.equal(parseQuantity('abc', true), null)
  assert.equal(parseQuantity('1.5', false), null)
  assert.equal(parseQuantity('2', false), 2)
})

test('weight steps by a tenth of a kilo and money rounds to piasters', () => {
  assert.equal(adjustQuantity(1, 1, true), 1.1)
  assert.equal(adjustQuantity(0.05, -1, true), 0)
  assert.equal(adjustQuantity(2, -1, false), 1)
  assert.equal(formatQuantity(1.5), '1.5')
  assert.equal(formatQuantity(1), '1')
  assert.equal(lineAmount(380, 0.75), 285)
  assert.equal(lineAmount(85, 0.35), 29.75)
})
