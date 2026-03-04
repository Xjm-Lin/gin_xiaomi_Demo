(function($){

    var app={
        init:function(){
    
            this.initSwiper();
            this.initNavSlide();
            this.initProductContentTab();
            this.initProductContentColor();
        },
        initSwiper:function(){    
            new Swiper('.swiper-container', {
                loop : true,
                navigation: {
                  nextEl: '.swiper-button-next',
                  prevEl: '.swiper-button-prev'                 
                },
                pagination: {
                    el: '.swiper-pagination',
                    clickable :true
                }
                
            });
        },
        initNavSlide:function(){
             $("#nav_list>li").hover(function(){

                $(this).find('.children-list').show();
             },function(){
                $(this).find('.children-list').hide(); 
             })          

        },
        // Tab标签切换的js
        initProductContentTab:function(){
            $(function () {
                $('.detail_info .detail_info_item:first').addClass('active');
                $('.detail_list li:first').addClass('active');
                $('.detail_list li').click(function () {
                    var index = $(this).index();
                    $(this).addClass('active').siblings().removeClass('active');
                    $('.detail_info .detail_info_item').removeClass('active').eq(index).addClass('active');

                })
            })
        },
        //颜色选中的js
        initProductContentColor:function(){
            var _that=this;
            $("#color_list .banben").first().addClass("active");
            $("#color_name").html($("#color_list .active .yanse").html())//获取商品颜色
            $("#color_list .banben").click(function(){
                $(this).addClass("active").siblings().removeClass("active");

                $("#color_name").html($("#color_list .active .yanse").html())//获取选中的商品颜色
                var goods_id=$(this).attr("goods_id")
                var color_id=$(this).attr("color_id")

                //使用ajax将获取到的商品id和商品颜色id传输到后台进行处理
                $.get("/product/getImgList",{"goods_id":goods_id,"color_id":color_id},function(response){
                    console.log(response);
                    if (response.success==true){
                        var swiperStr=""
                        for (var i = 0; i < response.result.length; i++) {
                            swiperStr+=`<div class="swiper-slide"><img src="`+response.result[i].img_url+`"/></div>`
                        }

                        $("#item_focus").html(swiperStr)
                        _that.initSwiper()
                    }
                })
            })
        }
        
    }   
    
    $(function(){
    
    
        app.init();
    })

    

})($)
