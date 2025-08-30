package httpadapter

import (
	"webservice/ports"

	"github.com/gorilla/mux"
)

const (
	apiServers      = "/api/v1/servers"
	apiOneServer    = "/api/v1/server/{id:[0-9]+}"
	apiPingServer   = "/api/v1/server/{id:[0-9]+}/ping"
	apiBrowseServer = "/api/v1/server/{id:[0-9]+}/browse"
	apiFileActions  = "/api/v1/server/{id:[0-9]+}/file"        // on POST FORMDATA { chunk, uploadId, chunkIndex, totalChunks }
	apiStartUpload  = "/api/v1/server/{id:[0-9]+}/file/init"   // FormData { fileName, fileSize, totalChunks, path } response uploadId
	apiFileUploadch = "/api/v1/server/{id:[0-9]+}/file/chunk"  // on POST FORMDATA { chunk, uploadId, chunkIndex, totalChunks } // надо как-то гет сделать чтобы можно было докидывать чанки
	apiFileStream   = "/api/v1/server/{id:[0-9]+}/file/stream" // GET parameters: path, offset, length
)

type HttpHandler struct {
	serverService ports.ServerPort
}

func NewServerHandler(serverService ports.ServerPort) *HttpHandler {
	return &HttpHandler{
		serverService: serverService,
	}
}

func (h HttpHandler) SetUpHandlers(r *mux.Router) {
	r.Use(CORSMiddleware)
	r.HandleFunc(apiServers, h.createServerHandler).Methods("POST")
	r.HandleFunc(apiServers, h.listServersHandler).Methods("GET") // list servers
	r.HandleFunc(apiOneServer, h.updateServerHandler).Methods("PUT")
	r.HandleFunc(apiOneServer, h.deleteServerHandler).Methods("DELETE")

	r.HandleFunc(apiPingServer, h.pingServerHandler).Methods("GET")      // ping server
	r.HandleFunc(apiBrowseServer, h.listdirServerHandler).Methods("GET") // browse server by id
	r.HandleFunc(apiOneServer, h.connectServerHandler).Methods("GET")    // connect to server by id
	r.HandleFunc(apiFileActions, h.getFileHandler).Methods("GET")        // get file from server by id and path
	r.HandleFunc(apiFileActions, h.putFilehandler).Methods("PUT")        // change file on server by id and path. only files with specific extension can be changed
	r.HandleFunc(apiFileActions, h.putFilehandler).Methods("POST")       // delete file on server by id and path
	r.HandleFunc(apiFileActions, h.handleGetFileInfo).Methods("HEAD")    // delete file on server by id and path

	r.HandleFunc(apiStartUpload, h.startUploadHandler).Methods("POST") // start file upload
	r.HandleFunc(apiFileUploadch, h.putChunkhandler).Methods("POST")   // upload file chunk

	r.HandleFunc(apiFileStream, h.streamFileContent).Methods("GET") // delete file on server by id and path
}
