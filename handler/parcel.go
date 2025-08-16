package handler

import (
	"log"
	"net/http"
	"parcelkeeper/database"
	"parcelkeeper/dto"
	"parcelkeeper/models"

	"github.com/gin-gonic/gin"
)

func GetParcels(c *gin.Context) {
	var parcels []models.Parcel
	if err := database.DB.Find(&parcels).Error; err != nil {
		c.JSON(500, gin.H{"error": "failed to fetch parcels"})
		return
	}
	c.JSON(200, parcels)
}

func GetParcelByID(c *gin.Context) {
	id := c.Param("id")
	var parcel models.Parcel
	if err := database.DB.First(&parcel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Parcel not found"})
		return
	}
	c.JSON(http.StatusOK, parcel)
}

func CreateParcel(c *gin.Context) {
	var input dto.CreateParcelDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力値が不正です"})
		return
	}

	parcel := models.Parcel{
		Name:       input.Name,
		Sender:     input.Sender,
		ArrivalAt:  input.ArrivalAt,
		PickedUpAt: "",    // 初期値
		Status:     false, // 未受取
	}

	if err := database.DB.Create(&parcel).Error; err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登録に失敗しました"})
		return
	}

	c.JSON(http.StatusCreated, parcel)
}

func UpdateParcel(c *gin.Context) {
	id := c.Param("id")
	var parcel models.Parcel
	if err := database.DB.First(&parcel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Parcel not found"})
		return
	}

	var input dto.UpdateParcelDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力値が不正です"})
		return
	}

	parcel.Name = input.Name
	parcel.Sender = input.Sender
	parcel.ArrivalAt = input.ArrivalAt
	parcel.PickedUpAt = input.PickedUpAt
	parcel.Status = input.Status

	if err := database.DB.Save(&parcel).Error; err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新に失敗しました"})
		return
	}

	c.JSON(http.StatusOK, parcel)
}

func DeleteParcel(c *gin.Context) {
	id := c.Param("id")
	var parcel models.Parcel
	if err := database.DB.First(&parcel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Parcel not found"})
		return
	}

	if err := database.DB.Delete(&parcel).Error; err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "削除に失敗しました"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Parcel deleted successfully"})
}
