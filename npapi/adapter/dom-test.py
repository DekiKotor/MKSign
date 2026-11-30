"""Local real HTML DOM test: no navigation to UJP and no network submission."""
from pathlib import Path
from playwright.sync_api import sync_playwright
markup = '''<!doctype html><form id="login" name="login" method="post" action="https://etax-fl.ujp.gov.mk/"></form>
<input name="userName" value="synthetic-user"><input name="password" type="password" value="synthetic-password">
<input name="j_captcha_response" value="synthetic-captcha"><input name="Submit" type="submit" value="Sign in">'''
source = (Path(__file__).parent / 'repair.js').read_text()
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path='/usr/bin/chromium', headless=True, args=['--no-sandbox','--disable-dev-shm-usage'])
    context=browser.new_context(service_workers='block')
    context.route('**/*',lambda route: route.abort())
    page=context.new_page(); page.set_content('<iframe></iframe>')
    frame=page.frames[1]; frame.set_content(markup)
    # Actual HTML nodes and methods, with a synthetic origin descriptor to avoid network access.
    def apply(origin):
        return frame.evaluate('''origin => { '''+source+''';
          var d = {location:{origin:origin,host:'etax-fl.ujp.gov.mk'},forms:document.forms,
            getElementById:document.getElementById.bind(document),querySelectorAll:document.querySelectorAll.bind(document),
            createElement:document.createElement.bind(document)};
          return repairLogin(d); }''',origin)
    assert frame.evaluate('document.forms[0].elements.length')==0
    assert apply('https://etax-fl.ujp.gov.mk')=='FORM_REPAIR_PASS'
    assert frame.evaluate('document.forms[0].elements.length')==4
    assert apply('https://etax-fl.ujp.gov.mk')=='ALREADY_ASSOCIATED'
    frame.evaluate('''() => { window.captured=null; document.forms[0].addEventListener('submit', e=>{
       e.preventDefault(); window.captured=Object.fromEntries(new FormData(e.target,e.submitter)); }); }''')
    frame.locator('input[name=Submit]').click()
    assert frame.evaluate('window.captured')=={'userName':'synthetic-user','password':'synthetic-password','j_captcha_response':'synthetic-captcha','Submit':'Sign in'}
    frame.set_content(markup)
    assert frame.evaluate('document.forms[0].elements.length')==0
    assert apply('https://etax-fl.ujp.gov.mk')=='FORM_REPAIR_PASS'
    print('PASS real HTML DOM frame repair, native submit event with synthetic data, replacement document')
    frame.set_content(markup)
    assert apply('https://example.invalid')=='SKIP_ORIGIN'
    assert frame.evaluate('document.forms[0].elements.length')==0
    print('PASS real HTML DOM synthetic wrong-origin guard')
    browser.close()
