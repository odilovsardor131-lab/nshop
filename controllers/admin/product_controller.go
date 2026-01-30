package controllers

import (
	"fmt"
	"log"
	"mime/multipart"
	"nshop/database/core"
	"nshop/models"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ProductController struct {
	BaseController
}

func (c *ProductController) List() {
	var products []models.Product
	if err := core.DB.Find(&products).Error; err != nil {
		log.Println(err)
	}
	c.Data["Products"] = products
	c.TplName = "admin/product/list.html"
}

func (c *ProductController) CreateFrom() {
	c.TplName = "admin/product/create.html"
}

func (c *ProductController) Create() {
	c.TplName = "admin/product/create.html"

	var product models.Product
	product.Name = c.GetString("Name")
	product.Price, _ = c.GetFloat("Price", 0)
	product.Quantity, _ = c.GetUint64("Quantity", 0)
	product.Unit = c.GetString("Unit")
	product.Description = c.GetString("Description")

	file, header, err := c.GetFile("Image")
	if err != nil {
		log.Println(err)
		product.Image = "/static/img/no_product.png"
	} else {
		defer func(file multipart.File) { _ = file.Close() }(file)

		uploadPath := "static/uploads"

		_ = os.MkdirAll(uploadPath, 0755)

		// unikal nom
		ext := filepath.Ext(header.Filename)

		fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

		savePath := uploadPath + "/" + fileName

		// faylni saqlash
		err = c.SaveToFile("Image", savePath)
		if err != nil {
			log.Println("Save error:", err)
			product.Image = "/static/img/no_product.png"
		} else {
			product.Image = "/" + savePath
		}
	}

	core.DB.Create(&product)

	c.Redirect("/app/product/list", 302)
	return
}

func (c *ProductController) EditFrom() {
	id := c.Ctx.Input.Param(":id")
	var product models.Product
	if err := core.DB.Where("id = ?", id).First(&product).Error; err != nil {
		log.Println(err)
		return
	}
	c.Data["Product"] = product
	c.TplName = "admin/product/edit.html"
}

func (c *ProductController) Update() {
	c.TplName = "admin/product/edit.html"

	id := c.Ctx.Input.Param(":id")
	var product models.Product
	if err := core.DB.Where("id = ?", id).First(&product).Error; err != nil {
		log.Println(err)
		return
	}

	product.Name = c.GetString("Name")
	product.Price, _ = c.GetFloat("Price", 0)
	product.Quantity, _ = c.GetUint64("Quantity", 0)
	product.Unit = c.GetString("Unit")
	product.Description = c.GetString("Description")

	core.DB.Save(&product)

	c.Redirect(fmt.Sprintf("/app/product/show/%d", product.ID), 302)
	return
}

func (c *ProductController) Delete() {

	id := c.Ctx.Input.Param(":id")

	var product models.Product
	if err := core.DB.Where("id = ?", id).First(&product).Error; err != nil {
		log.Println(err)
		return
	}

	// "/static/uploads/xxx.png" → "static/uploads/xxx.png"
	imagePath := strings.TrimPrefix(product.Image, "/")

	if product.Image != "/static/img/no_product.png" {
		_ = os.Remove(imagePath)
	}

	if err := core.DB.Delete(&product).Error; err != nil {
		log.Println(err)
		return
	}

	c.Redirect("/app/product/list", 302)
}

func (c *ProductController) Show() {
	id := c.Ctx.Input.Param(":id")
	var product models.Product
	if err := core.DB.Where("id = ?", id).First(&product).Error; err != nil {
		log.Println(err)
		return
	}
	c.Data["Product"] = product
	c.TplName = "admin/product/show.html"
}
