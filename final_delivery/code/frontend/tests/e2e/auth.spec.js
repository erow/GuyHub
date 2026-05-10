const { test, expect } = require('@playwright/test')

test.describe('Auth form basic validation', () => {
  test('注册表单前端校验', async ({ page }) => {
    await page.goto('/register')
    await page.fill('input[type="text"]', '')
    await page.fill('input[type="email"]', 'invalid-email')
    await page.fill('input[type="password"]', '123')
    await page.click('button:has-text("注册")')
    // 由于是原生的前端验证/显示，确保有错误提示文本
    await expect(page.locator('text=请输入有效的邮箱地址').first()).toBeVisible()
  })

  test('登录表单前端校验', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="text"]', '')
    await page.fill('input[type="password"]', '')
    await page.click('button:has-text("登录")')
    await expect(page.locator('text=请输入用户名或邮箱').first()).toBeVisible()
  })
})
