package handlers
import (
 "diary-backend/config"
    "diary-backend/models"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"

)

//creating notes
func CreateNote(c *gin.Context){

	userID:=c.GetInt("user_id")
	var input struct{

		Title string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
        }

		if err:=c.ShouldBindJSON(&input); err!=nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
			return
		}

		_,err:=config.DB.Exec(
		"INSERT INTO notes (user_id, title, content, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)",
        userID, input.Title, input.Content, time.Now(), time.Now(),
    	
		)
		if err!=nil{
   c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create note"})
        return
		}
    c.JSON(http.StatusCreated, gin.H{"message": "Note created successfully"})

}

//Displaying the notes
func GetNotes(c *gin.Context){

    userID := c.GetInt("user_id")
    

 rows, err := config.DB.Query("SELECT id, title, content, created_at, updated_at FROM notes WHERE user_id=$1", userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notes"})
        return
    }
    defer rows.Close()

	notes:=[]models.Note{}
	for rows.Next(){
		var note models.Note
 if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse notes"})
            return
        }
        note.UserID = userID
        notes = append(notes, note)
	}
	    c.JSON(http.StatusOK, notes)

}

// Update Notes
func UpdateNote(c *gin.Context){
	UserID:=c.GetInt("user_id")
	noteID:=c.Param("id")


	var input struct {
		Title string `jso:"title" binding:"required"`
		Content string `jso:"content" binding:"required"`
	}

	if err:=c.ShouldBindJSON(&input); err!=nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
return
	}
	var ownerID int
	err:=config.DB.QueryRow("SELECT user_id FROM notes WHERE id=$1", noteID).Scan(&ownerID)
	 if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
        return
    }
    if ownerID != UserID {
        c.JSON(http.StatusForbidden, gin.H{"error": "You don’t have permission to update this note"})
        return
    }
	  _, err = config.DB.Exec(
        "UPDATE notes SET title=$1, content=$2, updated_at=$3 WHERE id=$4",
        input.Title, input.Content, time.Now(), noteID,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update note"})
        return
    }
	    c.JSON(http.StatusOK, gin.H{"message": "Note updated successfully"})

}


//Delete the Notes
func DeleteNote(c *gin.Context) {
    userID := c.GetInt("user_id")
    noteID := c.Param("id")


	var ownerID int
    err := config.DB.QueryRow("SELECT user_id FROM notes WHERE id=$1", noteID).Scan(&ownerID)
     
	if err!=nil{
		c.JSON(http.StatusNotFound,gin.H{"error":"Note not found"})
		return
	}

	  if ownerID != userID {
        c.JSON(http.StatusForbidden, gin.H{"error": "You don’t have permission to delete this note"})
        return
    }

	  _, err = config.DB.Exec("DELETE FROM notes WHERE id=$1", noteID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Note deleted successfully"})



}