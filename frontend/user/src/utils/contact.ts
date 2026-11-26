/**
 * 判断微信联系方式是否为二维码图片地址（https:// 或 /uploads/）。
 */
export function isWeChatImage(raw?: string | null): boolean {
  const value = String(raw || '').trim()
  return value.startsWith('https://') || value.startsWith('/uploads/')
}
