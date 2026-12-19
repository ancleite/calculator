import { useState } from 'react'
import './App.css'
import { requestCalculation, UNEXPECTED_RESPONSE_MESSAGE } from './calculatorApi'
import type { Operation } from './calculatorApi'

type Operator = { operation: Operation; symbol: string; buttonName: string }

const OPERATORS = {
  divide: { operation: 'divide', symbol: '÷', buttonName: 'Divide' },
  multiply: { operation: 'multiply', symbol: '×', buttonName: 'Multiply' },
  subtract: { operation: 'subtract', symbol: '−', buttonName: 'Subtract' },
  add: { operation: 'add', symbol: '+', buttonName: 'Add' },
} satisfies Record<Operation, Operator>

type PendingOperation = { firstOperand: number; operator: Operator }

// typing: the display shows the number being entered.
// awaitingNextNumber: an operator was pressed; the next digit starts a new number.
// showingResult / showingError: the display shows the outcome of a calculation;
//   the next digit starts a new calculation.
// calculating: waiting for the backend.
type Status = 'typing' | 'awaitingNextNumber' | 'showingResult' | 'showingError' | 'calculating'

type CalculatorState = {
  display: string
  expression: string[]
  pendingOperation: PendingOperation | null
  status: Status
}

const INITIAL_STATE: CalculatorState = {
  display: '0',
  expression: [],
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

function afterDigitEntered(state: CalculatorState, digit: string): CalculatorState {
  switch (state.status) {
    case 'typing':
      if (digit === '.') {
        return state.display.includes('.') ? state : { ...state, display: state.display + '.' }
      }
      return { ...state, display: state.display === '0' ? digit : state.display + digit }
    case 'awaitingNextNumber':
      return { ...state, display: startOfNumber(digit), status: 'typing' }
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
  const isShowingError = state.status === 'showingError'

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

  function pressClear() {
    setState(INITIAL_STATE)
  }

  // Asks the backend for the result of the pending operation, using the number
  // on the display as the second operand. closingToken ends the expression: the
  // next operator or "=".
  async function completePendingOperation(
    closingToken: string,
    afterResult: (result: number) => Omit<CalculatorState, 'expression'>,
  ) {
    if (state.pendingOperation === null) return

    const { firstOperand, operator } = state.pendingOperation
    const expression = [
      ...state.expression,
      withoutTrailingDecimalPoint(state.display),
      closingToken,
    ]

    setState({ ...state, status: 'calculating' })
    try {
      const result = await requestCalculation(operator.operation, firstOperand, Number(state.display))
      setState({ ...afterResult(result), expression })
    } catch (error) {
      setState({
        display: errorMessageOf(error),
        expression,
        pendingOperation: null,
        status: 'showingError',
      })
    }
  }

  const displayClassName =
    state.display.length > LONG_DISPLAY_LENGTH ? 'display-value display-value-long' : 'display-value'

  function digitKey(digit: string, className = 'key key-digit') {
    return (
      <button type="button" className={className} disabled={isCalculating} onClick={() => pressDigit(digit)}>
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
        disabled={isCalculating || isShowingError}
        onClick={() => pressOperator(operator)}
      >
        {operator.symbol}
      </button>
    )
  }

  return (
    <main className="calculator">
      <h1 className="calculator-title">Calculator</h1>

      <div className="calculator-display">
        <div className="expression" role="note" aria-label="Expression">
          {state.expression.join(' ')}
        </div>
        <div className={displayClassName} role="status" aria-label="Display">
          {state.display}
        </div>
      </div>

      <div className="keypad">
        <button
          type="button"
          className="key key-operator key-clear"
          aria-label="Clear"
          disabled={isCalculating}
          onClick={pressClear}
        >
          C
        </button>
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

        {digitKey('0', 'key key-digit key-zero')}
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
          disabled={isCalculating || isShowingError}
          onClick={pressEquals}
        >
          =
        </button>
      </div>
    </main>
  )
}

export default App
