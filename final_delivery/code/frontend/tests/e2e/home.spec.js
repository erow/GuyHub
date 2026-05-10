const { test, expect } = require('@playwright/test')

test('首页显示并可导航到登录与注册', async ({ page, baseURL }) => {
  await page.goto('/')
  // 检查标题文案存在
  await expect(page.locator('text=欢迎来到 GuyHub')).toBeVisible()
  // 检查导航链接
  await expect(page.locator('a:has-text("登录")')).toBeVisible()
  await expect(page.locator('a:has-text("注册")')).toBeVisible()

  // 导航到登录页并检查表单存在
  await page.click('a:has-text("登录")')
  await expect(page).toHaveURL(/\/login/)
  await expect(page.locator('text=登录 GuyHub')).toBeVisible()

  // 返回首页并导航到注册页
  await page.goto('/')
  await page.click('a:has-text("注册")')
  await expect(page).toHaveURL(/\/register/)
  await expect(page.locator('text=注册 GuyHub')).toBeVisible()
})
