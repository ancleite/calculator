// Operations that take two numbers and can be chained: 10 + 5 × 2.
export type BinaryOperation = 'add' | 'subtract' | 'multiply' | 'divide' | 'power'

// percent(a, b) is b percent of a. sqrt takes a single number.
export type Operation = BinaryOperation | 'percent' | 'sqrt'

export const COULD_NOT_REACH_SERVER_MESSAGE = 'Could not reach the server'
export const UNEXPECTED_RESPONSE_MESSAGE = 'Unexpected response from the server'

type ResponseBody = { result?: unknown; error?: unknown } | null

// requestCalculation asks the backend to apply the operation to the operands
// and returns the result. An operation on a single number needs no second
// operand. When the calculation is not possible it throws an Error whose
// message is meant to be shown to the user.
export async function requestCalculation(
  operation: Operation,
  firstOperand: number,
  secondOperand?: number,
): Promise<number> {
  let response: Response
  try {
    response = await fetch('/api/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operation, a: firstOperand, b: secondOperand }),
    })
  } catch {
    throw new Error(COULD_NOT_REACH_SERVER_MESSAGE)
  }

  const body = await readJsonBody(response)

  if (!response.ok) {
    // The backend reports every error as {"error": "message"}.
    throw new Error(typeof body?.error === 'string' ? body.error : UNEXPECTED_RESPONSE_MESSAGE)
  }
  if (typeof body?.result !== 'number') {
    throw new Error(UNEXPECTED_RESPONSE_MESSAGE)
  }
  return body.result
}

async function readJsonBody(response: Response): Promise<ResponseBody> {
  try {
    return await response.json()
  } catch {
    return null
  }
}
