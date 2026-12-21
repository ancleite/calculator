import { useState } from 'react'
import './App.css'
import { requestCalculation, UNEXPECTED_RESPONSE_MESSAGE } from './calculatorApi'
import type { BinaryOperation } from './calculatorApi'

type Operator = { operation: BinaryOperation; symbol: string; keyLabel: string; buttonName: string }

const OPERATORS = {
  divide: { operation: 'divide', symbol: '÷', keyLabel: '÷', buttonName: 'Divide' },
  multiply: { operation: 'multiply', symbol: '×', keyLabel: '×', buttonName: 'Multiply' },
  subtract: { operation: 'subtract', symbol: '−', keyLabel: '−', buttonName: 'Subtract' },
  add: { operation: 'add', symbol: '+', keyLabel: '+', buttonName: 'Add' },
  power: { operation: 'power', symbol: '^', keyLabel: 'xʸ', buttonName: 'Power' },
} satisfies Record<BinaryOperation, Operator>

type PendingOperation = { firstOperand: number; operator: Operator }

// typing: the display shows the number being entered.
// awaitingNextNumber: an operator was pressed; the next digit starts a new number.
// showingOperand: a key such as √ replaced the second number with its result; the
//   pending operation is still waiting to be completed.
// showingResult / showingError: the display shows the outcome of a calculation;
//   the next digit starts a new calculation.
// calculating: waiting for the backend.
type Status =
  | 'typing'
  | 'awaitingNextNumber'
  | 'showingOperand'
  | 'showingResult'
  | 'showingError'
  | 'calculating'

type CalculatorState = {
  display: string
  expression: string[]
  // How the number on the display appears in the expression when a key such as
  // √ replaced the number that was typed, for example "√(16)".
  operandExpression: string | null
  pendingOperation: PendingOperation | null
  status: Status
}

const INITIAL_STATE: CalculatorState = {
  display: '0',
  expression: [],
  operandExpression: null,
  pendingOperation: null,
  status: 'typing',
}

const LONG_DISPLAY_LENGTH = 12

function startOfNumber(digit: string) {
  return digit === '.' ? '0.' : digit
}

function withoutTrailingDecimalPoint(number: string) {
  return number.replace(/\.$/, '')
}

function expressionText(state: CalculatorState) {
  const operand = state.operandExpression === null ? [] : [state.operandExpression]
  return [...state.expression, ...operand].join(' ')
}

// Like the Windows Calculator, a percentage after + or − is taken from the first
// number (200 + 10% is 200 + 20). After ×, ÷ or ^ it is the number divided by
// 100 (50 × 10% is 50 × 0.1), and with no operation pending it is 0.
function baseOfPercentage(pendingOperation: PendingOperation | null) {
  if (pendingOperation === null) return 0
  const { operation } = pendingOperation.operator
  return operation === 'add' || operation === 'subtract' ? pendingOperation.firstOperand : 1
}

function afterDigitEntered(state: CalculatorState, digit: string): CalculatorState {
  switch (state.status) {
    case 'typing':
      if (digit === '.') {
        return state.display.includes('.') ? state : { ...state, display: state.display + '.' }
      }
      return { ...state, display: state.display === '0' ? digit : state.display + digit }
    case 'awaitingNextNumber':
      return { ...state, display: startOfNumber(digit), status: 'typing' }
    case 'showingOperand':
      return { ...state, display: startOfNumber(digit), operandExpression: null, status: 'typing' }
    case 'showingResult':
    case 'showingError':
      return { ...INITIAL_STATE, display: startOfNumber(digit) }
    case 'calculating':
      return state
  }
}

function errorMessageOf(error: unknown) {
  return error instanceof Error ? error.message : UNEXPECTED_RESPONSE_MESSAGE
}

function App() {
  const [state, setState] = useState<CalculatorState>(INITIAL_STATE)

  const isCalculating = state.status === 'calculating'
  const isOperationDisabled = isCalculating || state.status === 'showingError'

  function pressDigit(digit: string) {
    setState(afterDigitEntered(state, digit))
  }

  function pressOperator(operator: Operator) {
    const { display, expression, pendingOperation, status } = state

    if (status === 'awaitingNextNumber' && pendingOperation !== null) {
      setState({
        ...state,
        expression: [...expression.slice(0, -1), operator.symbol],
        pendingOperation: { ...pendingOperation, operator },
      })
      return
    }

    if (pendingOperation === null) {
      setState({
        display,
        expression: [withoutTrailingDecimalPoint(display), operator.symbol],
        operandExpression: null,
        pendingOperation: { firstOperand: Number(display), operator },
        status: 'awaitingNextNumber',
      })
      return
    }

    // A chain: the backend completes the pending operation first, and its
    // result becomes the first operand of the operation just selected.
    void completePendingOperation(operator.symbol, (result) => ({
      display: String(result),
      pendingOperation: { firstOperand: result, operator },
      status: 'awaitingNextNumber',
    }))
  }

  function pressEquals() {
    void completePendingOperation('=', (result) => ({
      display: String(result),
      pendingOperation: null,
      status: 'showingResult',
    }))
  }

  function pressSquareRoot() {
    const operandText = `√(${state.operandExpression ?? withoutTrailingDecimalPoint(state.display)})`
    void replaceNumberWithResult('sqrt', Number(state.display), undefined, () => operandText, operandText)
  }

  function pressPercent() {
    const operandText = state.operandExpression ?? withoutTrailingDecimalPoint(state.display)
    void replaceNumberWithResult(
      'percent',
      baseOfPercentage(state.pendingOperation),
      Number(state.display),
      String,
      `${operandText}%`,
    )
  }

  function pressClear() {
    setState(INITIAL_STATE)
  }

  // Asks the backend for the result of the pending operation, using the number
  // on the display as the second operand. closingToken ends the expression: the
  // next operator or "=".
  async function completePendingOperation(
    closingToken: string,
    afterResult: (result: number) => Omit<CalculatorState, 'expression' | 'operandExpression'>,
  ) {
    if (state.pendingOperation === null) return

    const { firstOperand, operator } = state.pendingOperation
    const expression = [
      ...state.expression,
      state.operandExpression ?? withoutTrailingDecimalPoint(state.display),
      closingToken,
    ]

    setState({ ...state, status: 'calculating' })
    try {
      const result = await requestCalculation(operator.operation, firstOperand, Number(state.display))
      setState({ ...afterResult(result), expression, operandExpression: null })
    } catch (error) {
      setState({
        display: errorMessageOf(error),
        expression,
        operandExpression: null,
        pendingOperation: null,
        status: 'showingError',
      })
    }
  }

  // Replaces the number on the display with the result of an operation on that
  // number (√ or %). A pending operation is kept, to be completed later.
  async function replaceNumberWithResult(
    operation: 'sqrt' | 'percent',
    firstOperand: number,
    secondOperand: number | undefined,
    operandTextOf: (result: number) => string,
    operandTextOnError: string,
  ) {
    const { pendingOperation } = state
    const expression = pendingOperation === null ? [] : state.expression

    setState({ ...state, status: 'calculating' })
    try {
      const result = await requestCalculation(operation, firstOperand, secondOperand)
      setState({
        display: String(result),
        expression,
        operandExpression: operandTextOf(result),
        pendingOperation,
        status: pendingOperation === null ? 'showingResult' : 'showingOperand',
      })
    } catch (error) {
      setState({
        display: errorMessageOf(error),
        expression,
        operandExpression: operandTextOnError,
        pendingOperation: null,
        status: 'showingError',
      })
    }
  }

  const displayClassName =
    state.display.length > LONG_DISPLAY_LENGTH ? 'display-value display-value-long' : 'display-value'

  function digitKey(digit: string) {
    return (
      <button
        type="button"
        className="key key-digit"
        disabled={isCalculating}
        onClick={() => pressDigit(digit)}
      >
        {digit}
      </button>
    )
  }

  function operatorKey(operator: Operator) {
    return (
      <button
        type="button"
        className="key key-operator"
        aria-label={operator.buttonName}
        disabled={isOperationDisabled}
        onClick={() => pressOperator(operator)}
      >
        {operator.keyLabel}
      </button>
    )
  }

  function actionKey(buttonName: string, label: string, onPress: () => void, disabled: boolean) {
    return (
      <button
        type="button"
        className="key key-operator"
        aria-label={buttonName}
        disabled={disabled}
        onClick={onPress}
      >
        {label}
      </button>
    )
  }

  return (
    <main className="calculator">
      <h1 className="calculator-title">Calculator</h1>

      <div className="calculator-display">
        <div className="expression" role="note" aria-label="Expression">
          {expressionText(state)}
        </div>
        <div className={displayClassName} role="status" aria-label="Display">
          {state.display}
        </div>
      </div>

      <div className="keypad">
        {actionKey('Clear', 'C', pressClear, isCalculating)}
        {actionKey('Percent', '%', pressPercent, isOperationDisabled)}
        {actionKey('Square root', '√', pressSquareRoot, isOperationDisabled)}
        {operatorKey(OPERATORS.divide)}

        {digitKey('7')}
        {digitKey('8')}
        {digitKey('9')}
        {operatorKey(OPERATORS.multiply)}

        {digitKey('4')}
        {digitKey('5')}
        {digitKey('6')}
        {operatorKey(OPERATORS.subtract)}

        {digitKey('1')}
        {digitKey('2')}
        {digitKey('3')}
        {operatorKey(OPERATORS.add)}

        {operatorKey(OPERATORS.power)}
        {digitKey('0')}
        <button
          type="button"
          className="key key-digit"
          aria-label="Decimal point"
          disabled={isCalculating}
          onClick={() => pressDigit('.')}
        >
          .
        </button>
        <button
          type="button"
          className="key key-equals"
          aria-label="Equals"
          disabled={isOperationDisabled}
          onClick={pressEquals}
        >
          =
        </button>
      </div>
    </main>
  )
}

export default App
