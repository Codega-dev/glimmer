//go:build js

package browser

import (
	"strings"
	"syscall/js"
)

// fileInput is the page's one <input type="file">, which every chooser uses, and
// filesChosen what takes the answer of the one that is open. A chooser that is
// cancelled, or that the browser does not open, so leaves nothing behind.
var (
	fileInput   js.Value
	filesChosen func([]js.Value)
)

func init() { SetFileChooser(chooseFiles) }

func chooseFiles(req FileRequest, done func([]File)) {
	if fileInput.IsUndefined() {
		fileInput = newFileInput()
	}
	filesChosen = func(chosen []js.Value) {
		// Reading waits for the browser, which a callback must not do.
		go func() {
			out := make([]File, len(chosen))
			for i, f := range chosen {
				out[i].Name = f.Get("name").String()
				if req.MaxBytes > 0 && f.Get("size").Float() > float64(req.MaxBytes) {
					out[i].Err = ErrFileTooLarge
					continue
				}
				out[i].Data, out[i].Err = readFile(f)
			}
			done(out)
		}()
	}
	fileInput.Set("accept", strings.Join(req.Accept, ","))
	fileInput.Set("multiple", req.Multiple)
	fileInput.Call("click")
}

func newFileInput() js.Value {
	doc := js.Global().Get("document")
	in := doc.Call("createElement", "input")
	in.Set("type", "file")
	in.Set("hidden", true)
	answered := js.FuncOf(func(js.Value, []js.Value) any {
		list := in.Get("files")
		chosen := make([]js.Value, list.Length())
		for i := range chosen {
			chosen[i] = list.Index(i)
		}
		in.Set("value", "") // or choosing the same file again is no change
		take := filesChosen
		filesChosen = nil
		if take != nil && len(chosen) > 0 {
			take(chosen)
		}
		return nil
	})
	in.Call("addEventListener", "change", answered)
	in.Call("addEventListener", "cancel", answered)
	doc.Get("body").Call("appendChild", in)
	return in
}

// readFile waits for the bytes of a File of the page. The browser reads them beside
// the page, which goes on drawing.
func readFile(f js.Value) ([]byte, error) {
	read, failed := make(chan js.Value, 1), make(chan js.Value, 1)
	to := func(ch chan js.Value) js.Func {
		return js.FuncOf(func(_ js.Value, args []js.Value) any {
			ch <- args[0]
			return nil
		})
	}
	onRead, onFailed := to(read), to(failed)
	defer onRead.Release()
	defer onFailed.Release()
	f.Call("arrayBuffer").Call("then", onRead, onFailed)
	select {
	case buf := <-read:
		src := js.Global().Get("Uint8Array").New(buf)
		data := make([]byte, src.Length())
		js.CopyBytesToGo(data, src)
		return data, nil
	case err := <-failed:
		return nil, js.Error{Value: err}
	}
}
