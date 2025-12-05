package browser

import (
	"fmt"
	"strings"

	"github.com/playwright-community/playwright-go"
)

type BrowserService struct {
	pw      *playwright.Playwright
	browser playwright.Browser
	page    playwright.Page
	// map ID -> selector/element handle?
	// Actually, we will use a persistent JS map on the page or attributes.
}

func NewBrowserService() *BrowserService {
	return &BrowserService{}
}

func (b *BrowserService) Start(headless bool) error {
	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("could not start playwright: %w", err)
	}
	b.pw = pw

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(headless),
	})
	if err != nil {
		return fmt.Errorf("could not launch browser: %w", err)
	}
	b.browser = browser

	// Create a context with viewport and permissions if needed
	ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
		Viewport: &playwright.Size{Width: 1280, Height: 800},
	})
	if err != nil {
		return fmt.Errorf("could not create context: %w", err)
	}

	page, err := ctx.NewPage()
	if err != nil {
		return fmt.Errorf("could not create page: %w", err)
	}
	b.page = page

	return nil
}

func (b *BrowserService) Stop() {
	if b.browser != nil {
		b.browser.Close()
	}
	if b.pw != nil {
		b.pw.Stop()
	}
}

func (b *BrowserService) Navigate(url string) error {
	if !strings.HasPrefix(url, "http") {
		url = "https://" + url
	}
	_, err := b.page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	return err
}

func (b *BrowserService) GetURL() string {
	return b.page.URL()
}

// Element represents an interactive element on the page
type Element struct {
	ID      int    `json:"id"`
	TagName string `json:"tagName"`
	Text    string `json:"text"`
	Type    string `json:"type"` // input, button, link, etc.
}

// GetInteractiveTree injects a script to find interactive elements,
// assigns them a temporary ID attribute, and returns a text representation.
func (b *BrowserService) GetInteractiveTree() (string, error) {
	// JS script to find elements, tag them, and return info
	script := `
	(() => {
		// Reset previous IDs if any? For now, we just re-tag everything.
		// Ideally we want stable IDs but for a simple loop, re-tagging is fine 
		// as long as we don't reference old IDs in the next turn.
		
		let idCounter = 1;
		const elements = [];
		
		function isVisible(elem) {
			if (!elem) return false;
			const style = window.getComputedStyle(elem);
			if (style.display === 'none' || style.visibility === 'hidden' || style.opacity === '0') return false;
			const rect = elem.getBoundingClientRect();
			return rect.width > 0 && rect.height > 0;
		}
		
		// Select interesting elements
		const selector = 'a, button, input, textarea, select, [role="button"], [role="link"], [onclick]';
		const candidates = document.querySelectorAll(selector);
		
		candidates.forEach(el => {
			if (!isVisible(el)) return;
			
			const id = idCounter++;
			el.setAttribute('data-agent-id', id);
			
			let text = el.innerText || el.value || el.placeholder || el.getAttribute('aria-label') || "";
			text = text.slice(0, 100).replace(/\s+/g, ' ').trim(); // Truncate and clean
			
			elements.push({
				id: id,
				tagName: el.tagName.toLowerCase(),
				text: text,
				type: el.tagName.toLowerCase()
			});
		});
		
		return elements;
	})()
	`

	result, err := b.page.Evaluate(script)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate script: %w", err)
	}

	// Parse result
	// result is []interface{}
	list, ok := result.([]interface{})
	if !ok {
		return "", fmt.Errorf("script returned unexpected type")
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Page URL: %s\nInteractive Elements:\n", b.page.URL()))

	for _, item := range list {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		// Handle potential int or float64 for ID depending on Playwright/JS env
		var id int
		if v, ok := m["id"].(int); ok {
			id = v
		} else if v, ok := m["id"].(float64); ok {
			id = int(v)
		} else {
			continue
		}
		tag := m["tagName"].(string)
		text := m["text"].(string)

		sb.WriteString(fmt.Sprintf("[%d] <%s> %s\n", id, tag, text))
	}

	return sb.String(), nil
}

func (b *BrowserService) HighlightElements() error {
	// Optional: visual debugging
	return nil
}

func (b *BrowserService) Click(id int) error {
	// Find element by data-agent-id
	selector := fmt.Sprintf("[data-agent-id='%d']", id)
	// We use Locators in Playwright
	loc := b.page.Locator(selector)

	// Check if exists
	count, err := loc.Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("element with id %d not found", id)
	}

	return loc.Click()
}

func (b *BrowserService) Type(id int, text string) error {
	selector := fmt.Sprintf("[data-agent-id='%d']", id)
	loc := b.page.Locator(selector)

	count, err := loc.Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("element with id %d not found", id)
	}

	return loc.Fill(text)
}

func (b *BrowserService) Scroll(direction string) error {
	// simple scroll
	if direction == "down" {
		_, err := b.page.Evaluate("window.scrollBy(0, window.innerHeight)")
		return err
	} else {
		_, err := b.page.Evaluate("window.scrollBy(0, -window.innerHeight)")
		return err
	}
}

func (b *BrowserService) Screenshot(path string) error {
	_, err := b.page.Screenshot(playwright.PageScreenshotOptions{
		Path: playwright.String(path),
	})
	return err
}
