import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'

afterEach(() => {
  vi.unstubAllGlobals()
})

type CalculatePayload = { operation: string; a: number; b?: number }

type MockedAnswer = Response | Error

// Replaces fetch with a mock of the backend: its n-th answer is answers[n].
// An Error makes the request fail, like a network failure does.
function mockFetch(...answers: MockedAnswer[]) {
  const fetchMock = vi.fn<typeof fetch>()
  for (const answer of answers) {
    if (answer instanceof Error) {
      fetchMock.mockRejectedValueOnce(answer)
    } else {
      fetchMock.mockResolvedValueOnce(answer)
    }
  }
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function resultResponse(result: number) {
  return jsonResponse(200, { result })
}

// The backend reports every error as {"error": "message"}.
function errorResponse(status: number, message: string) {
  return jsonResponse(status, { error: message })
}

function mockCalculateApi(...results: number[]) {
  return mockFetch(...results.map(resultResponse))
}

function expectCalculateRequest(
  fetchMock: ReturnType<typeof mockFetch>,
  callIndex: number,
  expectedPayload: CalculatePayload,
) {
  expect(fetchMock.mock.calls.length).toBeGreaterThan(callIndex)
  const [url, options] = fetchMock.mock.calls[callIndex]

  expect(url).toBe('/api/calculate')
  expect(options?.method).toBe('POST')
  expect(new Headers(options?.headers).get('Content-Type')).toBe('application/json')
  // The operands must be JSON numbers: the backend rejects numeric strings.
  expect(JSON.parse(options?.body as string)).toEqual(expectedPayload)
}

function pressButton(name: string) {
  fireEvent.click(screen.getByRole('button', { name }))
}

function enterNumber(number: string) {
  for (const character of number) {
    pressButton(character === '.' ? 'Decimal point' : character)
  }
}

function readText(element: HTMLElement) {
  return (element.textContent ?? '').replace(/\s+/g, ' ').trim()
}

// Results arrive asynchronously, so both checks retry until they hold.
async function expectDisplay(expected: string) {
  await waitFor(() => expect(readText(screen.getByLabelText('Display'))).toBe(expected))
}

async function expectExpression(expected: string) {
  await waitFor(() => expect(readText(screen.getByLabelText('Expression'))).toBe(expected))
}

const calculations = [
  { buttonName: 'Add', symbol: '+', operation: 'add', first: '10', second: '5', result: 15 },
  { buttonName: 'Subtract', symbol: '−', operation: 'subtract', first: '10', second: '5', result: 5 },
  { buttonName: 'Multiply', symbol: '×', operation: 'multiply', first: '10', second: '5', result: 50 },
  { buttonName: 'Divide', symbol: '÷', operation: 'divide', first: '10', second: '4', result: 2.5 },
]

describe('layout', () => {
  it('renders the application title', () => {
    render(<App />)

    expect(screen.getByRole('heading', { name: 'Calculator' })).toBeInTheDocument()
  })

  it('renders the buttons of a basic calculator', () => {
    render(<App />)

    const expectedButtons = [
      ...'0123456789',
      'Decimal point',
      'Add',
      'Subtract',
      'Multiply',
      'Divide',
      'Equals',
      'Clear',
    ]
    for (const name of expectedButtons) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('starts with 0 on the display and an empty expression', async () => {
    render(<App />)

    await expectDisplay('0')
    await expectExpression('')
  })
})

describe('entering numbers', () => {
  it('shows the digits as they are entered', async () => {
    render(<App />)

    enterNumber('123')

    await expectDisplay('123')
    await expectExpression('')
  })

  it('does not show leading zeros', async () => {
    render(<App />)

    enterNumber('007')

    await expectDisplay('7')
  })

  it('enters decimal numbers', async () => {
    render(<App />)

    enterNumber('2.5')

    await expectDisplay('2.5')
  })

  it('shows a leading zero when a number starts with the decimal point', async () => {
    render(<App />)

    enterNumber('.5')

    await expectDisplay('0.5')
  })
})

describe('selecting operators', () => {
  it.each(calculations)(
    'moves the number to the expression when $buttonName is pressed, without calling the backend',
    async ({ buttonName, symbol }) => {
      const fetchMock = mockCalculateApi()
      render(<App />)

      enterNumber('10')
      pressButton(buttonName)

      await expectExpression(`10 ${symbol}`)
      await expectDisplay('10')
      expect(fetchMock).not.toHaveBeenCalled()
    },
  )

  it('starts a new number after an operator, keeping the expression', async () => {
    const fetchMock = mockCalculateApi()
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')

    await expectDisplay('5')
    await expectExpression('10 +')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('replaces the operator when another one is pressed right after it', async () => {
    const fetchMock = mockCalculateApi()
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    pressButton('Multiply')

    await expectExpression('10 ×')
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

describe('calculating', () => {
  it.each(calculations)(
    'asks the backend to $operation and shows its result',
    async ({ buttonName, symbol, operation, first, second, result }) => {
      const fetchMock = mockCalculateApi(result)
      render(<App />)

      enterNumber(first)
      pressButton(buttonName)
      enterNumber(second)
      expect(fetchMock).not.toHaveBeenCalled()
      pressButton('Equals')

      await expectDisplay(String(result))
      await expectExpression(`${first} ${symbol} ${second} =`)
      expect(fetchMock).toHaveBeenCalledTimes(1)
      expectCalculateRequest(fetchMock, 0, { operation, a: Number(first), b: Number(second) })
    },
  )

  it('sends decimal operands as numbers', async () => {
    const fetchMock = mockCalculateApi(5)
    render(<App />)

    enterNumber('2.5')
    pressButton('Multiply')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('5')
    expectCalculateRequest(fetchMock, 0, { operation: 'multiply', a: 2.5, b: 2 })
  })

  it('shows the results returned by the backend instead of calculating locally', async () => {
    // The mocked backend answers with values that are not the real arithmetic
    // results, so this test fails if the frontend does the math itself.
    const fetchMock = mockCalculateApi(42, 100)
    render(<App />)

    enterNumber('1')
    pressButton('Add')
    enterNumber('1')
    pressButton('Multiply')
    await expectDisplay('42')

    enterNumber('2')
    pressButton('Equals')
    await expectDisplay('100')

    expectCalculateRequest(fetchMock, 0, { operation: 'add', a: 1, b: 1 })
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 42, b: 2 })
  })
})

describe('chaining operations', () => {
  it('calculates each step with the backend as the next operator is pressed', async () => {
    const fetchMock = mockCalculateApi(15, 30)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Multiply')

    await expectDisplay('15')
    await expectExpression('10 + 5 ×')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'add', a: 10, b: 5 })

    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('30')
    await expectExpression('10 + 5 × 2 =')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 15, b: 2 })
  })

  it('continues from the result when an operator is pressed after equals', async () => {
    const fetchMock = mockCalculateApi(15, 30)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Equals')
    await expectDisplay('15')

    pressButton('Multiply')
    await expectExpression('15 ×')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('30')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 15, b: 2 })
  })

  it('starts a new calculation when a digit is entered after equals', async () => {
    const fetchMock = mockCalculateApi(15, 14)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Equals')
    await expectDisplay('15')

    enterNumber('7')
    await expectDisplay('7')
    await expectExpression('')

    pressButton('Multiply')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('14')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 7, b: 2 })
  })
})

describe('clearing', () => {
  it('resets the display and the expression', async () => {
    mockCalculateApi()
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Clear')

    await expectDisplay('0')
    await expectExpression('')
  })

  it('forgets the pending operation, so the next calculation starts from scratch', async () => {
    const fetchMock = mockCalculateApi(5)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    pressButton('Clear')
    enterNumber('7')
    pressButton('Subtract')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('5')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'subtract', a: 7, b: 2 })
  })
})

describe('backend errors', () => {
  // The mocked backend decides the error, so the operands only matter for the request.
  const backendErrors = [
    { status: 422, message: 'division by zero' },
    { status: 422, message: 'result is out of range' },
    { status: 500, message: 'internal server error' },
  ]

  it.each(backendErrors)(
    'shows the "$message" error returned with status $status',
    async ({ status, message }) => {
      const fetchMock = mockFetch(errorResponse(status, message))
      render(<App />)

      enterNumber('10')
      pressButton('Divide')
      enterNumber('0')
      pressButton('Equals')

      await expectDisplay(message)
      await expectExpression('10 ÷ 0 =')
      expect(fetchMock).toHaveBeenCalledTimes(1)
      expectCalculateRequest(fetchMock, 0, { operation: 'divide', a: 10, b: 0 })
    },
  )

  it('shows the error when a step of a chain fails', async () => {
    const fetchMock = mockFetch(errorResponse(422, 'division by zero'))
    render(<App />)

    enterNumber('10')
    pressButton('Divide')
    enterNumber('0')
    pressButton('Add')

    await expectDisplay('division by zero')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'divide', a: 10, b: 0 })
  })

  it('tells the user when the backend cannot be reached', async () => {
    mockFetch(new TypeError('Failed to fetch'))
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Equals')

    await expectDisplay('Could not reach the server')
    await expectExpression('10 + 5 =')
  })

  const unexpectedResponses = [
    {
      description: 'an error page that is not JSON',
      response: () =>
        new Response('<h1>Bad Gateway</h1>', {
          status: 502,
          headers: { 'Content-Type': 'text/html' },
        }),
    },
    {
      description: 'a success response without a result',
      response: () => jsonResponse(200, {}),
    },
  ]

  it.each(unexpectedResponses)(
    'shows a generic message for $description',
    async ({ response }) => {
      mockFetch(response())
      render(<App />)

      enterNumber('10')
      pressButton('Add')
      enterNumber('5')
      pressButton('Equals')

      await expectDisplay('Unexpected response from the server')
    },
  )
})

describe('after an error', () => {
  async function causeDivisionByZeroError() {
    enterNumber('10')
    pressButton('Divide')
    enterNumber('0')
    pressButton('Equals')
    await expectDisplay('division by zero')
  }

  it('starts a new calculation when a digit is entered', async () => {
    const fetchMock = mockFetch(errorResponse(422, 'division by zero'), resultResponse(9))
    render(<App />)
    await causeDivisionByZeroError()

    enterNumber('7')
    await expectDisplay('7')
    await expectExpression('')

    pressButton('Add')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('9')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 7, b: 2 })
  })

  it('goes back to 0 when the clear button is pressed', async () => {
    mockFetch(errorResponse(422, 'division by zero'))
    render(<App />)
    await causeDivisionByZeroError()

    pressButton('Clear')

    await expectDisplay('0')
    await expectExpression('')
  })
})

describe('advanced operation buttons', () => {
  it('renders the power, square root and percent buttons', () => {
    render(<App />)

    for (const name of ['Power', 'Square root', 'Percent']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })
})

describe('power', () => {
  it('asks the backend to raise the first number to the power of the second', async () => {
    const fetchMock = mockCalculateApi(1024)
    render(<App />)

    enterNumber('2')
    pressButton('Power')
    enterNumber('10')
    pressButton('Equals')

    await expectDisplay('1024')
    await expectExpression('2 ^ 10 =')
    expectCalculateRequest(fetchMock, 0, { operation: 'power', a: 2, b: 10 })
  })

  it('is evaluated left to right when chained', async () => {
    const fetchMock = mockCalculateApi(8, 16)
    render(<App />)

    enterNumber('2')
    pressButton('Power')
    enterNumber('3')
    pressButton('Multiply')
    await expectDisplay('8')
    await expectExpression('2 ^ 3 ×')
    expectCalculateRequest(fetchMock, 0, { operation: 'power', a: 2, b: 3 })

    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('16')
    await expectExpression('2 ^ 3 × 2 =')
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 8, b: 2 })
  })
})

describe('square root', () => {
  it('replaces the number on the display with its square root, sending only that number', async () => {
    const fetchMock = mockCalculateApi(4)
    render(<App />)

    enterNumber('16')
    pressButton('Square root')

    await expectDisplay('4')
    await expectExpression('√(16)')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'sqrt', a: 16 })
  })

  it('applies to the second number and keeps the pending operation', async () => {
    const fetchMock = mockCalculateApi(4, 13)
    render(<App />)

    enterNumber('9')
    pressButton('Add')
    enterNumber('16')
    pressButton('Square root')
    await expectDisplay('4')
    await expectExpression('9 + √(16)')

    pressButton('Equals')

    await expectDisplay('13')
    await expectExpression('9 + √(16) =')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 9, b: 4 })
  })

  it('applies to the number shown right after an operator', async () => {
    const fetchMock = mockCalculateApi(3, 12)
    render(<App />)

    enterNumber('9')
    pressButton('Add')
    pressButton('Square root')
    await expectDisplay('3')
    await expectExpression('9 + √(9)')
    expectCalculateRequest(fetchMock, 0, { operation: 'sqrt', a: 9 })

    pressButton('Equals')

    await expectDisplay('12')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 9, b: 3 })
  })

  it('completes the pending operation when an operator follows', async () => {
    const fetchMock = mockCalculateApi(4, 13)
    render(<App />)

    enterNumber('9')
    pressButton('Add')
    enterNumber('16')
    pressButton('Square root')
    await expectDisplay('4')
    pressButton('Multiply')

    await expectDisplay('13')
    await expectExpression('9 + √(16) ×')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 9, b: 4 })
  })

  it('continues from the result when an operator is pressed and nothing is pending', async () => {
    const fetchMock = mockCalculateApi(4, 5)
    render(<App />)

    enterNumber('16')
    pressButton('Square root')
    await expectDisplay('4')
    pressButton('Add')
    await expectExpression('4 +')
    enterNumber('1')
    pressButton('Equals')

    await expectDisplay('5')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 4, b: 1 })
  })

  it('starts a new number when a digit follows, keeping the pending operation', async () => {
    const fetchMock = mockCalculateApi(4, 16)
    render(<App />)

    enterNumber('9')
    pressButton('Add')
    enterNumber('16')
    pressButton('Square root')
    await expectDisplay('4')
    enterNumber('7')
    await expectDisplay('7')
    await expectExpression('9 +')
    pressButton('Equals')

    await expectDisplay('16')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 9, b: 7 })
  })

  it('can be applied repeatedly', async () => {
    const fetchMock = mockCalculateApi(4, 2)
    render(<App />)

    enterNumber('16')
    pressButton('Square root')
    await expectDisplay('4')
    pressButton('Square root')

    await expectDisplay('2')
    await expectExpression('√(√(16))')
    expectCalculateRequest(fetchMock, 1, { operation: 'sqrt', a: 4 })
  })

  it('shows the backend error and lets the user recover', async () => {
    const fetchMock = mockFetch(resultResponse(-4), errorResponse(422, 'result is undefined'))
    render(<App />)
    enterNumber('0')
    pressButton('Subtract')
    enterNumber('4')
    pressButton('Equals')
    await expectDisplay('-4')

    pressButton('Square root')

    await expectDisplay('result is undefined')
    await expectExpression('√(-4)')
    expectCalculateRequest(fetchMock, 1, { operation: 'sqrt', a: -4 })
    for (const name of ['Square root', 'Percent', 'Power', 'Add', 'Equals']) {
      expect(screen.getByRole('button', { name })).toBeDisabled()
    }

    pressButton('Clear')

    await expectDisplay('0')
    await expectExpression('')
  })
})

describe('percent', () => {
  const afterAddOrSubtract = [
    { buttonName: 'Add', symbol: '+', operation: 'add', result: 220 },
    { buttonName: 'Subtract', symbol: '−', operation: 'subtract', result: 180 },
  ]

  it.each(afterAddOrSubtract)(
    'after $buttonName, is a percentage of the first number',
    async ({ buttonName, symbol, operation, result }) => {
      const fetchMock = mockCalculateApi(20, result)
      render(<App />)

      enterNumber('200')
      pressButton(buttonName)
      enterNumber('10')
      pressButton('Percent')

      await expectDisplay('20')
      await expectExpression(`200 ${symbol} 20`)
      expectCalculateRequest(fetchMock, 0, { operation: 'percent', a: 200, b: 10 })

      pressButton('Equals')

      await expectDisplay(String(result))
      await expectExpression(`200 ${symbol} 20 =`)
      expectCalculateRequest(fetchMock, 1, { operation, a: 200, b: 20 })
    },
  )

  const afterOtherOperators = [
    { buttonName: 'Multiply', symbol: '×', operation: 'multiply', first: '50', percent: '10', percentResult: 0.1, result: 5 },
    { buttonName: 'Divide', symbol: '÷', operation: 'divide', first: '50', percent: '10', percentResult: 0.1, result: 500 },
    { buttonName: 'Power', symbol: '^', operation: 'power', first: '2', percent: '50', percentResult: 0.5, result: 1.414213562373095 },
  ]

  it.each(afterOtherOperators)(
    'after $buttonName, is the number divided by 100',
    async ({ buttonName, symbol, operation, first, percent, percentResult, result }) => {
      const fetchMock = mockCalculateApi(percentResult, result)
      render(<App />)

      enterNumber(first)
      pressButton(buttonName)
      enterNumber(percent)
      pressButton('Percent')

      await expectDisplay(String(percentResult))
      await expectExpression(`${first} ${symbol} ${percentResult}`)
      expectCalculateRequest(fetchMock, 0, { operation: 'percent', a: 1, b: Number(percent) })

      pressButton('Equals')

      await expectDisplay(String(result))
      await expectExpression(`${first} ${symbol} ${percentResult} =`)
      expectCalculateRequest(fetchMock, 1, { operation, a: Number(first), b: percentResult })
    },
  )

  it('is a percentage of zero when no operation is pending', async () => {
    const fetchMock = mockCalculateApi(0)
    render(<App />)

    enterNumber('5')
    pressButton('Percent')

    await expectDisplay('0')
    await expectExpression('0')
    expectCalculateRequest(fetchMock, 0, { operation: 'percent', a: 0, b: 5 })
  })

  it('completes the pending operation when an operator follows', async () => {
    const fetchMock = mockCalculateApi(20, 220)
    render(<App />)

    enterNumber('200')
    pressButton('Add')
    enterNumber('10')
    pressButton('Percent')
    await expectDisplay('20')
    pressButton('Multiply')

    await expectDisplay('220')
    await expectExpression('200 + 20 ×')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 200, b: 20 })
  })

  it('starts a new number when a digit follows, keeping the pending operation', async () => {
    const fetchMock = mockCalculateApi(20, 205)
    render(<App />)

    enterNumber('200')
    pressButton('Add')
    enterNumber('10')
    pressButton('Percent')
    await expectDisplay('20')
    enterNumber('5')
    await expectDisplay('5')
    await expectExpression('200 +')
    pressButton('Equals')

    await expectDisplay('205')
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 200, b: 5 })
  })
})
