# Go REST API

I have been writing Go http services for a while now, looking for the best practices and project structures that I could find and come up with.

This is my *magnum opus*. These patterns provide dependency injection, centralized error handling and flexibility that makes writing unit tests easy.

## Folder structure:

- **cmd/api**: application entry point and life cycle, contains API surface.
- **config**: configurations
- **handlers**: handlers/controllers
- **middleware**: middleware functions
- **store/db**: data layer

## Patterns:

These design patterns make life easy and I like them.

### App struct:

```go
type App struct {
	Config *config.Config
	Logger *slog.Logger
	Store  *store.Store
}

func NewApp(config *config.Config) *App {
	return &App{
		Config: config,
		Logger: slog.New(slog.NewTextHandler(config.LoggerOutput, config.LoggerOptions)),
		Store:  store.NewStore(),
	}
}
```

This is a very common pattern in Go, you have your dependencies and life cycle in one struct in the main package. Some people argue against it saying that it get's messy once you have many dependencies but I wouldn't say that it is an issue because this struct should only be used for initalization logic not business logic.

### Error handling:

```go
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

func (h HandlerFunc) HandleErr(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
            logger.Error(err.Error())

            IndentedJSON(w, map[string]any{"Error": err.Error()})
		}
	}
}
```

We can make a custom HandlerFunc that returns an error in order to centralize our error handling. This avoids having to handle each error inside it's handler which get's very ugly and repetitive. We give this HandlerFunc a HandleErr method that returns a regular http.HandlerFunc but it's errors have been handled and a response alerting the client has been made. We can also make a custom ErrorHandler struct that provides that wrapper like this:

```go
type ErrorHandler struct {
    Logger *slog.Logger
    Renderer *Renderer
}

func (eh *ErrorHandler) WrapTodoFunc(h TodoFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if err := h(w, r); err != nil {
            eh.Logger.Error(err.Error())
            eh.Renderer.Render(w, err.Error())
        }
    }
}
```

Now you have all of your error handling logic in one struct and don't have to pass error handling dependencies for each handler. Both patterns are good but the great thing about them is that they work very well once you add custom errors and have multiple different types of HandlerFunc's for different areas of your app.

I also would like to add that you can add the wrapper methods on your App struct, which is also nice.

### Middleware:

```go
type MiddlewareFunc func(next http.Handler) http.Handler

func Wrap(mm ...MiddlewareFunc) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		for _, m := range slices.Backward(mm) {
			next = m(next)
		}
		return next
	}
}
```

This is a pattern that you see all the time when working with STL http services, we make middleware functions that wrap our router in middleware logic, pretty cool.

## Conclusion

I spent **waaaayy** to much time on this, I should have built actual apps. In my defense, highschool takes a lot of my time and it's hard for me to make a project if I can't work on it constantly, lol.
