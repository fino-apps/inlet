package middleware

import "net/http"

type RouteMiddleware func(Route) []Middleware

// Route describes a single HTTP binding at registration time.
type Route struct {
	MethodName  string
	BindingName string
	Method      string
	Path        string
}

// WrapRoute applies route-specific middleware without affecting the global chain.
func WrapRoute(route Route, next http.Handler) http.Handler {
	return Chain(next, RouteMiddlewares(route)...)
}

func RouteMiddlewares(route Route) []Middleware {
	return route.Use(bindingMiddleware)
}

func (route Route) Use(groups ...RouteMiddleware) []Middleware {
	middlewares := make([]Middleware, 0, len(groups))
	for _, group := range groups {
		if group != nil {
			middlewares = append(middlewares, group(route)...)
		}
	}

	return middlewares
}

func bindingMiddleware(route Route) []Middleware {
	switch route.BindingName {
	case "GetWorkspace":
		return getWorkspaceMiddleware(route)
	case "SaveRoot":
		return saveRootMiddleware(route)
	case "SaveConnection":
		return saveConnectionMiddleware(route)
	case "RemoveSource":
		return removeSourceMiddleware(route)
	case "ListFiles":
		return listFilesMiddleware(route)
	case "CreateFolder":
		return createFolderMiddleware(route)
	case "RenameFile":
		return renameFileMiddleware(route)
	case "DeleteFile":
		return deleteFileMiddleware(route)
	case "SaveTask":
		return saveTaskMiddleware(route)
	case "DeleteTask":
		return deleteTaskMiddleware(route)
	case "RunTask":
		return runTaskMiddleware(route)
	case "EnqueueTransfer":
		return enqueueTransferMiddleware(route)
	case "ListTransfers":
		return listTransfersMiddleware(route)
	case "CancelTransfer":
		return cancelTransferMiddleware(route)
	case "RetryTransfer":
		return retryTransferMiddleware(route)
	case "ClearTransfer":
		return clearTransferMiddleware(route)
	default:
		return nil
	}
}

func getWorkspaceMiddleware(Route) []Middleware {
	return nil
}

func saveRootMiddleware(Route) []Middleware {
	return nil
}

func saveConnectionMiddleware(Route) []Middleware {
	return nil
}

func removeSourceMiddleware(Route) []Middleware {
	return nil
}

func listFilesMiddleware(Route) []Middleware {
	return nil
}

func createFolderMiddleware(Route) []Middleware {
	return nil
}

func renameFileMiddleware(Route) []Middleware {
	return nil
}

func deleteFileMiddleware(Route) []Middleware {
	return nil
}

func saveTaskMiddleware(Route) []Middleware {
	return nil
}

func deleteTaskMiddleware(Route) []Middleware {
	return nil
}

func runTaskMiddleware(Route) []Middleware {
	return nil
}

func enqueueTransferMiddleware(Route) []Middleware {
	return nil
}

func listTransfersMiddleware(Route) []Middleware {
	return nil
}

func cancelTransferMiddleware(Route) []Middleware {
	return nil
}

func retryTransferMiddleware(Route) []Middleware {
	return nil
}

func clearTransferMiddleware(Route) []Middleware {
	return nil
}
