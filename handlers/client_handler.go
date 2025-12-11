package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/fletiszi/server/models"
    "github.com/fletiszi/server/services"
)

// GET /clients - Buscar todos (com paginação)
func GetAllClients(c *gin.Context) {
    clientService := services.NewClientService()  // ✅ Cria aqui
    
    limit := 10
    offset := 0

    if l := c.Query("limit"); l != "" {
        if val, err := strconv.Atoi(l); err == nil && val > 0 {
            limit = val
        }
    }

    if o := c.Query("offset"); o != "" {
        if val, err := strconv.Atoi(o); err == nil && val >= 0 {
            offset = val
        }
    }

    clients, err := clientService.GetAllClients(limit, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Erro ao buscar clientes",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data":  clients,
        "count": len(clients),
    })
}

// GET /clients/:id - Buscar por ID
func GetClientByID(c *gin.Context) {
    clientService := services.NewClientService()  // ✅ Cria aqui
    
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "ID inválido",
        })
        return
    }

    client, err := clientService.GetClientByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, client)
}

// GET /clients/search - Buscar por query
func SearchClients(c *gin.Context) {
    clientService := services.NewClientService()  // ✅ Cria aqui
    
    query := c.Query("q")
    if query == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Parâmetro 'q' é obrigatório",
        })
        return
    }

    clients, err := clientService.SearchClients(query)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Erro na busca",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data":  clients,
        "count": len(clients),
    })
}

// POST /clients - Criar cliente (requer admin)
func CreateClient(c *gin.Context) {
    clientService := services.NewClientService()  // ✅ Cria aqui
    
    var client models.Client

    if err := c.ShouldBindJSON(&client); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    if err := clientService.CreateClient(&client); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusCreated, client)
}

// PUT /clients/:id - Atualizar (requer admin)
func UpdateClient(c *gin.Context) {
    clientService := services.NewClientService()  // ✅ Cria aqui
    
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "ID inválido",
        })
        return
    }

    var updates models.Client
    if err := c.ShouldBindJSON(&updates); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    if err := clientService.UpdateClient(uint(id), &updates); err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Cliente atualizado com sucesso",
    })
}

// DELETE /clients/:id - Deletar (requer admin)
func DeleteClient(c *gin.Context) {
    clientService := services.NewClientService()  // ✅ Cria aqui
    
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "ID inválido",
        })
        return
    }

    if err := clientService.DeleteClient(uint(id)); err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Cliente deletado com sucesso",
    })
}