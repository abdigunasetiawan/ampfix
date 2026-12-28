import { chromium } from 'playwright'
import assert from 'node:assert/strict'
import { preview } from 'astro'
import { mkdirSync } from 'node:fs'
mkdirSync('.screens',{recursive:true})
const server=await preview({server:{port:4293,host:'127.0.0.1'}})
const browser=await chromium.launch({channel:'chrome',headless:true})
try {
  const page=await browser.newPage({reducedMotion:'reduce',colorScheme:'light',permissions:['clipboard-read','clipboard-write']})
  const base='http://127.0.0.1:'+server.port+(process.env.AMPFIX_BASE||'').replace(/\/$/,'')
  for(const w of [1440,390,768,320,1024]){
    await page.setViewportSize({width:w,height:920})
    assert.equal((await page.goto(base+'/')).status(),200)
    assert(await page.evaluate(()=>Array.from(document.images).every(i=>i.naturalWidth>0)))
    await page.evaluate(()=>document.fonts.ready)
    await page.screenshot({path:'.screens/'+w+'.png'})
    assert.equal(await page.locator('[data-frame]:visible').count(),1)
    assert.match(await page.locator('[data-frame]:visible').innerText(),/AP001/)
    assert.equal(await page.locator('#motion').innerText(),'Putar animasi')
    await page.locator('#motion').click()
    assert.equal(await page.locator('#motion').innerText(),'Jeda animasi')
    await page.locator('#motion').click()
    await page.locator('#copy').click()
    assert.equal(await page.evaluate(()=>navigator.clipboard.readText()),'irm "https://ampfix.vercel.app/run/" | iex')
    await page.locator('#theme').click()
    assert.equal(await page.locator('html').getAttribute('data-theme'),'dark')
    await page.reload()
    assert.equal(await page.locator('html').getAttribute('data-theme'),'dark')
    await page.screenshot({path:'.screens/dark-'+w+'.png'})
    await page.locator('#faq summary').first().click()
    assert.equal(await page.locator('header').evaluate(el=>el.getBoundingClientRect().top),0)
    await page.locator('#theme').click()
    for(const lang of ['id','en']){
      for(const code of ['', 'AP001','MY001','PH001','AP002','PM002','MY003']){
        const response=await page.goto(base+'/'+lang+'/'+(code?'errors/'+code+'/':''))
        assert.equal(response.status(),200)
        assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),lang+' '+code+' '+w)
        if(!code) await page.screenshot({path:'.screens/'+lang+w+'.png'})
      }
    }
    await page.getByLabel('Bahasa Indonesia').click()
    assert(page.url().endsWith('/id/errors/MY003/'))
    console.log('OK',w)
  }
  await page.goto(base+'/')
  for(const suffix of ['','.sha256'])assert.equal(await page.locator('a[href="https://github.com/abdigunasetiawan/ampfix/releases/download/v1.0.0/ampfix-windows-amd64.zip'+suffix+'"]').count(),1)
  assert.equal(await page.locator('#command-text').textContent(),'irm "https://ampfix.vercel.app/run/" | iex')
  await page.emulateMedia({reducedMotion:'no-preference'})
  await page.clock.install()
  await page.reload()
  assert.match(await page.locator('[data-frame]:visible').innerText(),/irm/)
  await page.clock.runFor(3200)
  assert.match(await page.locator('[data-frame]:visible').innerText(),/Periksa XAMPP/)
  await page.clock.runFor(3000)
  assert.match(await page.locator('[data-frame]:visible').innerText(),/AP001/)
  await page.locator('#motion').click()
  await page.clock.runFor(5500)
  assert.match(await page.locator('[data-frame]:visible').innerText(),/AP001/)
} finally {await browser.close();await server.stop()}
