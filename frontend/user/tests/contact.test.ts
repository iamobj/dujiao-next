import test from 'node:test'
import assert from 'node:assert/strict'
import { isWeChatImage } from '../src/utils/contact.ts'

test('isWeChatImage detects https URLs and /uploads/ paths', () => {
  assert.equal(isWeChatImage('https://cdn.example.com/wechat-qr.png'), true)
  assert.equal(isWeChatImage('  /uploads/reseller/qr.webp  '), true)
  assert.equal(isWeChatImage('my_wechat_id'), false)
  assert.equal(isWeChatImage('http://example.com/qr.png'), false)
  assert.equal(isWeChatImage(''), false)
  assert.equal(isWeChatImage(null), false)
})
